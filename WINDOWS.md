# Windows

Windows 10 and 11 on x64 are the initial target. Native Windows testing of the overlay is still required. Use Warframe in Borderless Fullscreen.

## Build

Go 1.27.4 or newer is required. No C compiler is needed.

From PowerShell in the repository directory:

```powershell
$env:CGO_ENABLED = "0"
New-Item -ItemType Directory -Force cmd | Out-Null
go build -trimpath -ldflags="-H=windowsgui" -o cmd/void_cascador.exe .
go test ./...
go vet ./...
```

From macOS with Make:

```sh
make windows
```

This creates `cmd/void_cascador-windows-amd64.exe`. Cross-compilation does not run Windows tests.

## Run

```powershell
.\cmd\void_cascador.exe
.\cmd\void_cascador.exe -preview-animation
.\cmd\void_cascador.exe -preview-tray-icon
.\cmd\void_cascador.exe -corner top-right -display 2
.\cmd\void_cascador.exe -console
.\cmd\void_cascador.exe -log "D:\Logs\EE.log"
```

The default game log is `%LOCALAPPDATA%\Warframe\EE.log`. It is opened read-only with sharing enabled for reads, writes and deletion. The application does not inject code into Warframe.

The application log is `%LOCALAPPDATA%\void_cascador\logs\void_cascador.log`. Rotation occurs on the first write after 72 hours. Archives are retained.

Launching the executable from Explorer starts the overlay and tray icon without a console window. Select “Выход” from the tray menu to quit. With `-console`, logs go to the launching terminal or redirected output. If neither is available, the application opens a console.

## Validation on Windows

Run `-preview-animation` first. Check the slide animation, rotating yellow border, one-second exit pulse and click-through behavior over the desktop and Warframe. Check the tray menu while the overlay is hidden, monitor selection and mixed display scaling.

Run the application during a mission. Check room ordering, the first-cleanse highlight, hiding after two distinct cleanses and subsequent mission detection. Run the tests on Windows to exercise shared log access and rotation.

The Win32 renderer uses GDI and layered windows. Its rendering differs slightly from the macOS AppKit renderer. Exclusive fullscreen and Windows virtual desktop switching have not been verified.
