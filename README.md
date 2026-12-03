# Pixelgruft (Beta)

Roguelike-Pixel-Breaker in Go mit reiner Win32-Grafik.

**Spielen:** [Pixelgruft.exe](Pixelgruft.exe) herunterladen und starten. Das Spiel prüft beim Start,
ob es eine neuere Version gibt (`version.txt`), und aktualisiert sich auf Knopfdruck selbst.

**Selbst bauen:**

```
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui -s -w" -o Pixelgruft.exe .
```
