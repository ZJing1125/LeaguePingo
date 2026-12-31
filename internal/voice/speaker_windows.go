package voice

import (
	"context"
	"golang.org/x/sys/windows"
	"runtime"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"

	"leaguepingo/internal/apperrors"
)

// SAPI 5 installed desktop tokens only. Keep all COM references on one thread.
func systemSpeak(ctx context.Context, text string, volume int) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		// COM S_FALSE means the thread already uses this apartment model.
		if code, ok := err.(*ole.OleError); !ok || code.Code() != 1 {
			return err
		}
	}
	defer ole.CoUninitialize()
	object, err := oleutil.CreateObject("SAPI.SpVoice")
	if err != nil {
		return err
	}
	defer object.Release()
	v, err := object.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer v.Release()
	tokens, err := oleutil.CallMethod(v, "GetVoices", "Language=804", "")
	if err != nil {
		return err
	}
	defer tokens.Clear()
	if tokens.ToIDispatch() == nil {
		return apperrors.New(apperrors.VoiceUnavailable)
	}
	token, err := oleutil.CallMethod(tokens.ToIDispatch(), "Item", 0)
	if err != nil {
		return err
	}
	defer token.Clear()
	if token.ToIDispatch() == nil {
		return apperrors.New(apperrors.VoiceUnavailable)
	}
	if _, err = oleutil.PutPropertyRef(v, "Voice", token.ToIDispatch()); err != nil {
		return err
	}
	if _, err = oleutil.PutProperty(v, "Volume", volume); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// Async plain text. Purge pending audio on the same apartment on cancellation.
	if _, err = oleutil.CallMethod(v, "Speak", text, 1|16); err != nil {
		return err
	}
	for ctx.Err() == nil {
		done, err := oleutil.CallMethod(v, "WaitUntilDone", 35)
		if err != nil {
			return err
		}
		complete := done.Val != 0
		done.Clear()
		if complete {
			return nil
		}
	}
	_, _ = oleutil.CallMethod(v, "Speak", "", 1|2)
	return ctx.Err()
}

// The pinned buffer must outlive asynchronous WinMM playback, including purge.
func playClip(ctx context.Context, b []byte, d time.Duration) (bool, error) {
	var pin runtime.Pinner
	pin.Pin(&b[0])
	defer pin.Unpin()
	play := windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")
	if err := play.Find(); err != nil {
		return false, err
	}
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	ok, _, err := play.Call(uintptr(unsafe.Pointer(&b[0])), 0, 1|2|4)
	if ok == 0 {
		return false, err
	}
	defer play.Call(0, 0, 0)
	select {
	case <-ctx.Done():
		return true, ctx.Err()
	case <-time.After(d + 60*time.Millisecond):
		return true, nil
	}
}
