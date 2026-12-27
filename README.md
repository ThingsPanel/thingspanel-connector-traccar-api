# Traccar REST API (authorized assets)

Apache-2.0 growth connector candidate, read-only for fleets/assets the tenant is authorized to monitor. One Traccar server account per access point. Does not implement GPS protocol decoding; it uses Traccar's documented REST API. Does not discover devices on other accounts or expose historical location, personal attributes, commands or geofences.

- `base_url`: HTTPS base URL without /api, trailing slash optional. TLS certificate required; do not disable verification.
- `token`: bearer token from an authorized, restricted read-only account, and `source_id`: immutable unique access point scope.
- GET /api/devices for discovery and GET /api/positions without query for last known positions. No polling faster than once/minute in the supplied runtime. Traccar recommends WebSocket for streaming, which is not implemented. REST is deliberately bounded initial scope.
- Device identity derives from tenant-supplied unique source_id and server device ID; disabled devices excluded. Position must match both current device.positionId and position.deviceId, be valid, not outdated and have sane coordinates and timestamp ≤2h old (allow 5 min clock skew). Race between endpoint calls suppresses location until next sample rather than attaching another device's position.
- `tracker_status`, `position_valid`, `observed_at` available; a valid recent fix supplies `latitude`, `longitude`, `speed_kmh` (API knots × 1.852), `course_deg`, `altitude_m`, `accuracy_m`, `fix_time`. Optional fields absent when not present. On API failure no telemetry is sent. Position may be unchanged across polls; check source fix time rather than observed_at.
- Location is sensitive; deploy only for assets/trackers under the account owner's authorization with appropriate tenant access control, consent, retention and deletion arrangements.

Official sources: [Traccar Authentication](https://www.traccar.org/traccar-api/), [OpenAPI reference](https://www.traccar.org/api-reference/openapi.yaml), [API reference](https://www.traccar.org/api-reference).

## Test and deployment

`go test ./...` uses local TLS fixtures (test-only trusted certificate), verifies bearer authentication, mapping, source identity and rejection of cross-device data. `go build .` builds SDK executable. Connector Kit deployment environment requires `CONNECTOR_SERVICE_IDENTIFIER=traccar-api`. Manifest/catalog and Dockerfile are examples; real digest, signing and actual platform binding/MQTT validation remain necessary. No vendor credentials or live tracking data used.
