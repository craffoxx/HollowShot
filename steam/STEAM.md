# Steam-Vorbereitung

Das Spiel ist für Steam vorbereitet, braucht aber eine eigene App-ID (Steam Direct, 100 $).

1. Im Steamworks-Partnerbereich die Erfolge aus `achievements.csv` anlegen (API-Name, Name, Beschreibung).
2. `steam_api64.dll` aus dem Steamworks-SDK neben `Hollowshot.exe` legen.
3. Zum Testen außerhalb von Steam eine `steam_appid.txt` mit der App-ID daneben legen.
4. Steam Cloud: "Auto-Cloud" auf den Ordner `%APPDATA%\Hollowshot` (save.json, run.json) setzen. Dafür ist kein Code nötig.

Ohne die DLL läuft das Spiel ganz normal ohne Steam.
