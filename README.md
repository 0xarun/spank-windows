# spank-windows

## Project overview
`spank-windows` is a Windows-first Go 1.22+ impact detection engine that monitors input events and triggers a safe WAV playback path. The design prioritizes low idle CPU, bounded concurrency, graceful shutdown, and speaker protection.

## Architecture explanation
- `internal/input`: input backends implementing a shared `InputSource` interface.
- `internal/engine`: event detector pipeline with thresholding, cooldown, and safe forwarding.
- `internal/audio`: preloaded WAV playback with limiter, volume clamp, and max concurrency.
- `internal/safety`: reusable guards for rate limiting and volume clamping.
- `cmd/spank-windows`: CLI wiring, runtime setup, and Ctrl+C cancellation.

## Input backends explanation
- **MicrophoneInput (primary)**
  - Uses PortAudio on Windows (`windows && cgo`).
  - Reads small PCM buffers, computes RMS amplitude.
  - Maintains adaptive rolling baseline smoothing.
  - Fires impact events on baseline spike with sensitivity multiplier.
  - Enforces local 300ms cooldown and max 3 triggers per second.
- **AccelerometerInput (Windows stub)**
  - Compiles on Windows and returns a graceful unavailability error.
  - No panic and no COM complexity.
- **KeyboardInput (debug)**
  - Reads stdin and emits event when space is pressed.

## Safety guarantees
- Minimum 300ms gap guard between accepted events.
- Global trigger rate limit: 3 events/second.
- Audio playback bounded to 2 concurrent streams.
- Soft limiter clamps samples to prevent clipping spikes.
- Output volume clamped to maximum 0.8.
- Buffered/non-blocking event publishing to avoid deadlocks.
- Graceful context cancellation and controlled goroutine shutdown.

## Build instructions
```bash
go mod tidy
go build ./cmd/spank-windows
```

## Run examples
```bash
spank-windows --mode mic --sensitivity 2.2
spank-windows --mode mic --sensitivity 2.5 --cooldown 300 --device 0
spank-windows --mode keyboard
spank-windows --mode accel
```

## How to add the WAV file
1. Create the folder if needed: `assets/`
2. Place your sound at `assets/impact.wav`
3. Optionally override with `--asset path/to/file.wav`

If the file is missing or invalid, startup logs a warning and continues safely with playback disabled.

## Troubleshooting
- **`microphone mode requires windows with cgo-enabled portaudio`**
  - Use Windows 10/11 and build with CGO enabled.
- **No sound output**
  - Verify `assets/impact.wav` exists and is a valid WAV file.
- **Accelerometer mode exits immediately**
  - Expected: current implementation is a Windows-only stub.
- **Keyboard mode not triggering instantly**
  - Press space in terminal input (console buffering may require Enter depending on shell).

## Future improvements
- Native Windows raw input capture mode with explicit WASAPI backend tuning.
- Configurable adaptive threshold profiles per environment.
- True low-latency keyboard hooks for debug mode.
- Real accelerometer provider integration.
- Optional metrics endpoint for production observability.
