# Hollowshot (Beta)

![Icon](icon/icon256.png)

Roguelike-Pixel-Breaker in Go mit reiner Win32-Grafik (früher „Pixelgruft“).

**Spielen:** [Hollowshot.exe](Hollowshot.exe) herunterladen und starten. Das Spiel prüft beim Start,
ob es eine neuere Version gibt (`version.txt`), und aktualisiert sich auf Knopfdruck selbst.

**Selbst bauen:**

```
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui -s -w" -o Hollowshot.exe .
```

Das Programm-Icon steckt in `rsrc_windows_amd64.syso` (erzeugt aus `icon/res.rc` mit llvm-rc und llvm-cvtres).
`Pixelgruft.exe` liegt nur noch für die Selbst-Aktualisierung alter Versionen bei.
