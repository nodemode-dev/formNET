# Manual: Capture and HTTPS

FormNET records only what goes through its proxy. This page covers how to send a program's traffic there, how to let FormNET read HTTPS, and the switches in Preferences > Capture and Preferences > Other Devices.

## Point a program at the proxy

The proxy listens on `127.0.0.1:8761`. If that port is taken, FormNET picks a free one; Setup (Mod+4), Home and the status bar always show the real address.

- **One command:** `curl -x http://127.0.0.1:8761 http://example.com/`.
- **Most programs:** set `HTTPS_PROXY` and `HTTP_PROXY` to `http://127.0.0.1:8761` in the shell that starts them.
- **Setup view:** Help > Proxy Setup... (F1) opens Setup at the proxy card; **Point a program at the proxy** there has ready lines for Shell or PowerShell and for curl, Python, Node.js and Java. Pick the **Program** and **Shell**, then **Copy**.
- **Terminal panel:** with Preferences > Agents and Scripts > **Send the traffic of new terminal tabs to Flows** on, every new tab of the terminal panel already points at the proxy.
- **The whole computer (macOS and Windows):** Preferences > Capture > System Proxy > **Point this computer's proxy at FormNET while it runs**. FormNET puts the previous settings back when it stops, or at the next start if it did not stop cleanly. It lists the network services it changed. Linux has no switch ("Not supported").

A program that ignores proxy settings is not recorded. The Machine view still shows its connections.

## HTTPS and the root certificate

FormNET makes its own root certificate the first time it runs. Its private key stays in FormNET's data folder and is never served; only the certificate can be downloaded.

Preferences > Capture has three parts for this:

| Part | What it does |
| --- | --- |
| HTTPS | **Open HTTPS with the local root**: Auto (the default: opened while this computer trusts the root), On, or Off |
| Root Certificate | **Trust** state (Trusted on this computer or Not trusted yet), Fingerprint, Certificate file, Expires, the **Command** that trusts it with **Copy command**, and **Download ca.pem** |
| Passthrough | **Passthrough hosts**: hosts that are always tunnelled and never opened, for programs that pin their certificates. **Apply** saves the list |

To trust the root: Help > Trust the Root Certificate..., then run the copied command in a terminal. It trusts the root for your user only. Until the root is trusted (with Auto), HTTPS is tunnelled: Flows shows the host and the bytes, not the content, and the status bar says HTTPS tunnelled.

A program that refuses FormNET's certificate appears as a flow marked **Certificate refused**. Its detail pane offers **Add [host] to passthrough**.

## Upstream proxy

If your network requires a proxy, Preferences > Capture > Upstream Proxy > **Send FormNET's connections through another proxy**: an **Upstream proxy address** (http, https or socks5), an optional **User name** and **Password**, and **Hosts that go directly**. The password is kept in the system keychain (or FormNET's encrypted key file), never in the settings file. Loopback addresses never go to the upstream proxy.

## Capture from other devices

To record a phone or another computer on your network: Preferences > Other Devices (also Tools > Other Devices...).

1. Turn on **Let other devices on this network use the proxy**.
2. Enter **Allowed addresses** (one or more addresses or ranges; at least one is needed), then **Apply**.
3. On the other device, set the Wi-Fi proxy to the **Proxy server** and **Port** shown.
4. To open its HTTPS, visit the **Certificate page** (`http://formnet.cert/`) on that device and install the certificate. The page gives steps for Android and for another computer.

Only the proxy is opened to the network. FormNET's window, its data and its API stay reachable from this computer only. Connections from addresses outside the list are refused and counted. It is off until you turn it on; the choice and the list are kept in FormNET's settings across restarts.

## Related

[[User-Manual]] · [[Manual-Flows-and-Hosts]] · [[Manual-Settings]]
