# Mouse Physics + Window Modes (Apple Silicon)

Simple Go app that reads the Apple Silicon accelerometer and offers 6 terminal options:

1. Mouse Tilt
2. Window Gravity
3. Window Gravity Focused
4. All (Both mouse and window gravity)
5. Sensor Monitor
6. Exit

## Run

```bash
go build -o tilt-app .
sudo ./tilt-app
```

## Notes

- Accelerometer parsing follows [`olvvier/apple-silicon-accelerometer`](https://github.com/olvvier/apple-silicon-accelerometer).
- Device assumptions follow [`taigrr/spank`](https://github.com/taigrr/spank?tab=readme-ov-file).
- You may need Accessibility permission for terminal/binary when using mouse mode.
- Window Gravity mode requires Accessibility permission to move other apps' windows.
- All mode also requires Accessibility permission.
