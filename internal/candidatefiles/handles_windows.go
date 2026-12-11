//go:build windows

package candidatefiles

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

type held struct {
	file   *os.File
	closed bool
}

func openHeld(name string, directory, removable bool) (*held, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, errors.New("unsafe-path")
	}
	access := uint32(windows.GENERIC_READ | windows.GENERIC_WRITE | windows.DELETE)
	// Keep all file access exclusive through disposition/close. Sharing DELETE
	// would let another process move a verified file outside the workspace.
	share := uint32(0)
	flags := uint32(windows.FILE_FLAG_OPEN_REPARSE_POINT)
	if directory {
		access = windows.FILE_READ_ATTRIBUTES
		if removable {
			access |= windows.DELETE | windows.FILE_LIST_DIRECTORY
		}
		share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
		flags |= windows.FILE_FLAG_BACKUP_SEMANTICS
	}
	h, err := windows.CreateFile(p, access, share, nil, windows.OPEN_EXISTING, flags, 0)
	if err != nil {
		return nil, errors.New("in-use-or-inaccessible")
	}
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(h, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || (info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != directory {
		_ = windows.CloseHandle(h)
		return nil, errors.New("link-or-path-type")
	}
	return &held{file: os.NewFile(uintptr(h), "candidate-output")}, nil
}

func (h *held) close() {
	if h != nil && !h.closed {
		h.closed = true
		_ = h.file.Close()
	}
}

func (h *held) disposition(remove bool) error {
	var value byte
	if remove {
		value = 1
	}
	return windows.SetFileInformationByHandle(windows.Handle(h.file.Fd()), windows.FileDispositionInfo, (*byte)(unsafe.Pointer(&value)), 1)
}

func closeHeld(items []*held) {
	for i := len(items) - 1; i >= 0; i-- {
		items[i].close()
	}
}

// os.ReadDir opens without FILE_SHARE_DELETE. That conflicts with our held
// DELETE-access directory guard, so enumerate using a fresh read-only alias
// that explicitly shares deletion. The guard still prevents path replacement.
func readDirectory(name string) ([]os.DirEntry, error) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, errors.New("unsafe-path")
	}
	h, err := windows.CreateFile(p, windows.FILE_LIST_DIRECTORY|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, errors.New("changed-or-extra-contents")
	}
	f := os.NewFile(uintptr(h), name)
	defer f.Close()
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(h, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
		return nil, errors.New("link-or-path-type")
	}
	return f.ReadDir(-1)
}
