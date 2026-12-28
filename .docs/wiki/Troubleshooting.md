# Troubleshooting

Real failure modes, from the CHANGELOG, `BUILD_NOTES.md` and the HASHOUT logs, each with its fix.

## Capture

| Symptom | Cause | Fix |
| --- | --- | --- |
| HTTPS shows only host and bytes | The root is not trusted (with Open HTTPS with the local root on Auto), or the host is in the passthrough list | Help > Trust the Root Certificate..., run the copied command (`formnet ca trust` prints it); check Preferences > Capture > Passthrough |
| A program fails with a certificate error, and Flows shows "Certificate refused" | The program pins its certificates or keeps its own trust list | Add the host to passthrough (the detail pane offers it); for Node.js, Python or Java use the lines in Setup, which point the program at `ca.pem` |
| A program's traffic never appears | It ignores proxy settings | Use its own proxy option, or the system proxy switch (macOS, Windows). The Machine view still lists its connections |
| Requests to `localhost` services through the proxy are refused | The proxy never connects to FormNET's own addresses or to loopback reached through a host name | Address local services by IP (`127.0.0.1:PORT`), or do not proxy them |
| The window smoke found no flow when `HTTP_PROXY`, `HTTPS_PROXY` or `NO_PROXY` were set in the shell | Fixed in v0.12.1: the test request had gone straight to the test server | Update; FormNET itself reads none of those variables |
| A phone cannot use the proxy | Capture from other devices is off, or its address is not in Allowed addresses | Preferences > Other Devices: turn it on, add the address or range, Apply. Refused attempts are counted there |
| The system proxy stayed pointed at FormNET after a crash | FormNET did not stop cleanly | Start FormNET again (it restores at start), or run `formnet sysproxy restore`. If it says the record could not be read, check the proxy in the system's network settings yourself |
| The status bar says FormNET could not put back the proxy of a network service (macOS) | The service was unplugged or removed while FormNET pointed it at itself | Plug it back in and start FormNET again. If it was removed or renamed for good, quit FormNET and delete `sysproxy.json` in the data folder |
| The status bar says the root certificate expires soon or has expired | The root lasts two years and FormNET does not replace it by itself | Quit FormNET, move `ca.pem` out of the data folder, start FormNET, then trust the new root (Preferences > Capture > Root Certificate) |
| A response body rule or a response breakpoint did nothing, and the flow has a note | The answer is an event stream, is larger than 8 MiB, or had not finished after 5 seconds, so it was passed on as it came | Expected: such a body cannot be held back without stalling the program |
| Rules says the rules file could not be read | `rules.json` is damaged or from a newer FormNET | The next change keeps it as `rules.json.unreadable`; repair that file, quit FormNET and rename it back |

## The window and the desktop app

| Symptom | Cause | Fix |
| --- | --- | --- |
| A browser page says it cannot change anything | It has the session token but not the window key (a page from `formnet open`, or a second page) | Open the address `formnet serve` printed (with `#claim=`), once per run; or use the desktop app |
| A script that changed settings with the token gets refused | Since v0.12.0 only the window changes settings | Make the change in the window, or for agents use `formnet mcp`, which asks in the window |
| An agent's change is denied without a question | No FormNET window is open, or 90 seconds passed | Open the window and ask the agent to try again |
| The desktop app shows "FormNET's server did not start" | The server exited before its ready line, or 90 seconds passed | The dialog shows the server's last lines. A port held by another program is not a failure (the server moves aside); check the data folder's permissions and the key store message |
| The Linux AppImage crashed at start on Wayland | The bundled Wayland libraries were older than the system's EGL driver | Fixed in v0.12.0 (system libraries used); `FORMNET_BUNDLED_WAYLAND=1` brings the old behaviour back |
| The Windows installer stopped on a file in use | A running `formnet-server.exe` held its file | Fixed in v0.12.0: the installer stops it first |
| A console window flashed every two seconds on Windows | The machine view's netstat ran with a console | Fixed: netstat and tasklist run hidden |
| The Machine view shows odd states on a non-English Windows | netstat prints states in the system language | Rows are read by column position; an unknown state is shown as listening or established |
| The development client will not start | Port 5186 is taken (`strictPort`) | Stop the other program; FormNET's dev port moved from 5176 to 5186 in v0.12.0 to coexist with FormSurface |

## Keys and providers

| Symptom | Cause | Fix |
| --- | --- | --- |
| A key "cannot be read" | The keychain refused, or the sealed file's key is missing, the wrong size, or does not open it | FormNET reports this rather than treating the key as missing. Restore the key file in your config folder, or remove both the sealed file and its key to start over (saved keys are lost) |
| The key store is refused at start | The config folder is the data folder (`FORMNET_DATA` points there) | Use a separate data folder |
| Android: FormNET does not start and names a key error | The Keystore key cannot unwrap the data key | Clear the app's storage in Android's Settings (this removes saved keys and sessions) |
| The upstream proxy's password is gone from settings.json | Moved into the key store in v0.13.0 | Expected; if sealing failed, the warning names the error and the plain copy stays |

## Builds

| Symptom | Cause | Fix |
| --- | --- | --- |
| `./build_app` stops on a version mismatch | The `Makefile` and `web/package.json` disagree | Bump both ([[Releasing]]) |
| CI's notices step fails | A shipped dependency is not in `THIRD-PARTY-NOTICES.txt` | Regenerate with `tools/notices.py` (and `tools/collect_licenses.py` for Rust crates) |
| CI fails "em dash found in Markdown" | A U+2014 in a markdown file | Use an interpunct, a comma, a colon or parentheses |
| `formnet agents check` fails | The manifest, tool table or `.agents/skills` mirror is stale | `go run ./cmd/formnet agents sync` and commit |
| `setup/build_android` stops: "set ANDROID_SDK_ROOT" or "NDK did not install" | No SDK, or `sdkmanager` missing | Set `ANDROID_SDK_ROOT`, or set `NDK_HOME` to an installed NDK 28.2.13676358 |

## Related

[[Getting-Started]] · [[Development-Workflow]] · [[Android]]
