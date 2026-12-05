# Only observes the installer process this test starts; never enumerates games,
# reads user configuration or changes execution policy.
$ErrorActionPreference = 'Stop'
$p = Start-Process -FilePath $env:LP_TEST_INSTALLER -ArgumentList $env:LP_TEST_INSTALL_ARGS -PassThru
if (-not $p.WaitForExit(60000)) {
  $diagnostic = @{ phase = $env:LP_TEST_INSTALL_PHASE; state = 'timeout' }
  try {
    $p.Refresh()
    $diagnostic.cpuMilliseconds = [Math]::Round($p.TotalProcessorTime.TotalMilliseconds)
    $diagnostic.responding = $p.Responding
    Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class LPInstallerWindow {
  private delegate bool Visitor(IntPtr hwnd, IntPtr ignored);
  [DllImport("user32.dll")] private static extern bool EnumChildWindows(IntPtr hwnd, Visitor visitor, IntPtr ignored);
  [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint pid);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] private static extern IntPtr SendMessageTimeout(IntPtr hwnd, uint message, UIntPtr size, StringBuilder text, uint flags, uint timeout, out UIntPtr result);
  public static string[] Capture(IntPtr hwnd, uint owner) {
    var lines = new List<string>(); int visited = 0;
    Visitor capture = delegate(IntPtr child, IntPtr ignored) {
      if (++visited > 24) return false;
      uint actual; GetWindowThreadProcessId(child, out actual);
      if (actual == owner) {
        var text = new StringBuilder(512); UIntPtr result;
        SendMessageTimeout(child, 13, (UIntPtr)512, text, 2, 100, out result);
        if (text.Length > 0) lines.Add(text.ToString());
      }
      return lines.Count < 24;
    };
    capture(hwnd, IntPtr.Zero);
    if (hwnd != IntPtr.Zero) EnumChildWindows(hwnd, capture, IntPtr.Zero);
    return lines.ToArray();
  }
}
'@
    $diagnostic.windowText = [LPInstallerWindow]::Capture($p.MainWindowHandle, $p.Id)
  } catch {
    $diagnostic.windowObservation = 'unavailable'
  } finally {
    # The handle is exactly the test-owned child returned by Start-Process.
    try { $p.Kill(); $p.WaitForExit(5000) | Out-Null } catch {}
  }
  [Console]::Error.WriteLine(('Owned installer diagnostics: ' + ($diagnostic | ConvertTo-Json -Compress)))
  throw ('Owned test installer timed out: ' + $env:LP_TEST_INSTALL_PHASE)
}
Write-Output $p.ExitCode
