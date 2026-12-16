//go:build android

package machine

import (
	"context"
	"time"
)

const supported = false

// AndroidNote is why the machine view is off on Android: since Android 10 an
// app may not read the device's connection table (/proc/net), and without
// root nothing else lists other apps' connections.
const AndroidNote = "Android does not let apps read the device's connection table, so the machine view is not available on Android; the proxy, Flows and Hosts work."

func take(ctx context.Context) (Snapshot, error) {
	return Snapshot{Taken: time.Now(), Source: "android", Supported: false, Error: AndroidNote}, ErrUnsupported
}
