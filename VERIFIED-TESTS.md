# Verification (2026-12-27)

Go 1.25.5, Linux amd64. Actual local test commands: `go test -p 1 -count=1 -v ./...` (PASS 3/3), `go build -p 1 -buildvcs=false .` (exit 0; binary emitted outside repository).

* TestFixture: local TLS fixture verifies bearer authentication, device and latest position endpoints, SDK device list, exclusion of disabled devices, conversion from knots, and rejection of cross-device data and plaintext bearer endpoint.
* TestBindingLifecycle: mock ThingsPanel service access reconciliation, credential update and unbind.
* TestSDKEntryPoints: health, service/device config forms, read-only command unsupported.

No live account, real user location, vendor API, MQTT telemetry receiver, signed installer or UI tested. No Docker image built. Initial VCS status error from non-git workspace was resolved using -buildvcs=false and rerun. Apache-2.0 candidate is subject to maintainer verification of copied runtime/SDK license notices.
