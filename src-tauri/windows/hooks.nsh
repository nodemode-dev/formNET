!macro NSIS_HOOK_PREINSTALL
  nsExec::Exec '"$SYSDIR\taskkill.exe" /F /T /IM formnet-server.exe'
  Pop $0
  Sleep 800
!macroend

!macro NSIS_HOOK_PREUNINSTALL
  nsExec::Exec '"$SYSDIR\taskkill.exe" /F /T /IM formnet-server.exe'
  Pop $0
  Sleep 800
  ; The forced stop skips the server's own restore of the system proxy, so run it while the program is still there.
  nsExec::Exec /TIMEOUT=15000 '"$INSTDIR\formnet-server.exe" sysproxy restore'
  Pop $0
!macroend
