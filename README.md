# Tilt
Make your MacBook harder to use on purpose.

Uses the Apple Silicon accelerometer to turn laptop tilt into chaos: mouse drift, moving windows, focused-window shove mode, or all of them at once.

This project was heavily inspired by [Spank](https://github.com/taigrr/spank)

Note: This project was mostly written with AI. 

## Requirements

- macOS on Apple Silicon
- `sudo` (for IOKit HID accelerometer access)
- Accessibility permission (for moving mouse / windows)

## Install

Setup + run:

```bash
git clone https://github.com/LegendarySpy/tilt.git && cd tilt && go build -o tilt-app . && sudo ./tilt-app
```

Build locally:

```bash
git clone https://github.com/LegendarySpy/tilt.git
cd tilt
go build -o tilt-app .
sudo ./tilt-app
```

## Usage

Run:

```bash
sudo ./tilt-app
```

Then pick a mode with:

- Number keys (`1-6`)
- Arrow keys + `Enter`

## Modes

1. **Mouse Tilt**  
Tilt laptop, mouse moves.

2. **Window Gravity**  
Tilt laptop, visible windows drift with size-based mass (small windows move more, big windows move less).

3. **Window Gravity Focused**  
Only the currently focused window moves.

4. **All (Both mouse and window gravity)**  
Mouse + visible windows both move from the same tilt input.

5. **Sensor Monitor**  
Live raw accelerometer output (`X/Y/Z`) in terminal.

6. **Exit**  
Leave with dignity.

## How it works

- Reads raw accelerometer reports from `AppleSPUHIDDevice` via IOKit HID
- Calibrates neutral tilt at mode start
- Applies physics step integration (`gain`, damping, boost curve)
- Sends motion to:
  - `CGEvent` for mouse movement
  - Accessibility (`AXUIElement`) for window position updates

## Credits

- Sensor parsing inspired by [olvvier/apple-silicon-accelerometer](https://github.com/olvvier/apple-silicon-accelerometer)
- Runtime/device assumptions inspired (indefintely borrowed) by [taigrr/spank](https://github.com/taigrr/spank?tab=readme-ov-file)

## License

MIT
