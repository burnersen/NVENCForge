<div align="center">

# 🎬 NVENCForge

[English](README.md) · **Deutsch**

### Video draufziehen, kleiner zurückbekommen: Umwandeln auf der Grafikkarte, mit abgestimmter Qualität.

**NVENCForge wandelt unter Windows ganze Stapel von Videos nach H.265 oder AV1 um, mit eigenem Ablauf für DaVinci Resolve und verlustfreiem Teilen und Zusammenfügen.**
Kann HDR. Robust. Fertig für DaVinci Resolve. Eine EXE.

*⚙️ Umgewandelt wird auf einer NVIDIA-Grafikkarte mit NVENC, wenn du eine hast. Oder mit `-cpu` auf dem Prozessor, das läuft auf **jedem** PC (genau wie die Werkzeuge für DaVinci Resolve, Teilen und Zusammenfügen).*

*Das eigentliche Umwandeln übernimmt FFmpeg. NVENCForge kümmert sich um Automatik, Prüfung und Sicherheit drumherum.*

[![Windows x64](https://img.shields.io/badge/Windows-10%2F11%20x64-0078D6?logo=windows)](#-voraussetzungen)
[![NVIDIA NVENC](https://img.shields.io/badge/GPU-NVIDIA%20NVENC-76B900?logo=nvidia)](#-voraussetzungen)
[![AV1 Ready](https://img.shields.io/badge/AV1-RTX%2040%2B-orange)](TECHNICAL.md#av1-depth)
[![Written in Go](https://img.shields.io/badge/Made%20with-Go-00ADD8?logo=go)](TECHNICAL.md#building)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue)](#-lizenz)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Neuestes Release herunterladen](https://github.com/burnersen/NVENCForge/releases/latest)** · **[🌐 Webseite](https://tech.burnersen.de/tools/nvencforge/)** · **[🔏 Richtlinie zur Code-Signatur](CODE_SIGNING.md)** · **[☕ Spendier mir einen Kaffee](https://ko-fi.com/burnersen)**

*Kostenlos für alle, privat und im Beruf. Open Source unter der [GPLv3](#-lizenz).*

<img src=".github/screenshot.png" alt="NVENCForge wandelt einen 1080p-Clip um: Auto-CQ misst drei Probestücke, entscheidet sich für CQ 32 bei einem VMAF-Ziel von 95,5, und aus 263 MB werden voraussichtlich etwa 154 MB, 41 Prozent weniger" width="840">

</div>

> 💜 Gefällt dir NVENCForge? Ein ⭐ auf GitHub hilft, damit es sich für eine kostenlose Code-Signatur qualifiziert. Dann verschwindet die Windows-Warnung für alle.

> 🖥️ **Lieber klicken als tippen?** [NVENCForgeGUI](https://github.com/burnersen/NVENCForgeGUI) ist ein Fenster rund um diesen Konverter: Videos reinziehen, zusehen, fertig.

> ⚠️ Kostenlose Hobby-Software ohne Gewähr, Nutzung auf eigene Gefahr. Neu kodieren kostet immer etwas Qualität: Halte unabhängige Sicherungen von allem, was unersetzlich ist.

## ⚡ 30 Sekunden, ohne Anleitung

1. `NVENCForge.exe` herunterladen, eine einzelne Datei, nichts zu installieren.
2. Ein Video (oder einen ganzen Ordner) draufziehen.
3. Fertig. Die kleinere H.265-Datei liegt in `output`, das Original wartet unverändert in `originals`.

FFmpeg wird beim ersten Start automatisch geholt.

## ✨ Was es macht

- 🎚️ **Auto-CQ:** misst für jede Datei mit VMAF die passende Qualitätsstufe, statt zu raten. Dicke Dateien werden oft 20 bis 80 % kleiner.
- 🎯 **Nie größer:** Würde eine Datei nicht mindestens 7 % kleiner, wird sie verlustfrei umgepackt statt neu kodiert.
- 🌈 **Kann HDR**, 4K wird auf der Grafikkarte dekodiert und skaliert, bitgenau.
- 🛡️ **Vorsichtig mit deinen Dateien:** Originale werden erst verschoben, wenn das Ergebnis geprüft ist. Nichts wird gelöscht oder überschrieben.
- 🚦 **Robust:** erkennt Hänger, hat Ausweichwege für kaputte Streams, und mehrere Instanzen können sich einen Stapel teilen.
- 🌍 **Saubere Dateinamen:** `Movie (2016) [BluRay] x264.mkv` → `Movie.2016.h265.mkv`.

**Weitere Modi:** `-av1` (RTX 40 und neuer), `-mp4` für iPhone und Fernseher, `-8bit` für ältere Geräte, `-cpu` ohne NVIDIA-Karte, `-davinci`, damit DaVinci Resolve den Ton bekommt, `-split` und `-join` zum verlustfreien Teilen und Zusammenfügen, `-crop` gegen schwarze Balken. `NVENCForge.exe -help` zeigt alle Optionen.

Die Einstellungen stehen in `NVENCForge_Config.ini` neben der EXE. Du musst sie nicht anfassen, die Voreinstellungen sind gemessen.

## 💻 Voraussetzungen

- Windows 10/11 x64
- Zum Umwandeln auf der Grafikkarte eine NVIDIA-Karte mit 10-Bit-HEVC-NVENC (GTX 10 und neuer), für AV1 eine RTX 40 oder neuer. Ohne NVIDIA: `-cpu`.
- `-davinci`, `-split` und `-join` laufen auf jeder Hardware.

## 📖 Mehr

- **[Ausführliche Anleitung](MANUAL.md) (Englisch):** echte Messungen, jede Option, die Modi und die Einstellungen erklärt.
- **[Technische Seite](TECHNICAL.md) (Englisch):** jeder Eintrag der Einstellungsdatei, alle Sicherheitsnetze, selbst bauen.

## 🛡️ Warnungen von Windows SmartScreen und Virenscannern

Die EXE ist noch nicht signiert (eine kostenlose Signatur über die [SignPath Foundation](https://signpath.org) ist vorbereitet). Jedes Release wird von GitHub Actions aus diesem Repository gebaut ([Release-Ablauf](.github/workflows/release.yml)), nie auf einem privaten PC. Prüf sie bei [VirusTotal](https://www.virustotal.com), lies den Quelltext oder [bau sie selbst](TECHNICAL.md#building). Wenn SmartScreen den Start blockiert: **„Weitere Informationen“ → „Trotzdem ausführen“**.

## 📜 Lizenz

Freie Software unter der [GPLv3](LICENSE) (`GPL-3.0-only`): kostenlos für alle, privat und im Beruf. Wer sie weitergibt, muss den Quelltext unter derselben Lizenz mitgeben. Die offizielle Quelle ist [github.com/burnersen/NVENCForge](https://github.com/burnersen/NVENCForge).

### Code-Signatur und Datenschutz

Was signiert wird, wer es freigibt und was NVENCForge über das Netz schickt (nur der FFmpeg-Download): [Richtlinie zur Code-Signatur](CODE_SIGNING.md). Zum Deinstallieren löschst du den Ordner, in die Registry wird nichts geschrieben.

### FFmpeg

NVENCForge liefert FFmpeg **nicht** mit. Beim ersten Start lädt es einen offiziellen statischen Build des Projekts [BtbN FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) (GPL) auf deinen Rechner, oder du nimmst deine eigene Kopie. FFmpeg ist ein eigenes Werk des [FFmpeg-Projekts](https://ffmpeg.org) unter eigener Lizenz, NVENCForge ruft es als externes Programm auf. Diese Software nutzt Bibliotheken des FFmpeg-Projekts unter der GPL.

### Bestandteile von Dritten

Die EXE ist mit diesen Go-Bibliotheken gebaut. Jede behält ihre eigene Lizenz, und alle passen zur GPLv3:

- **MIT-Lizenz:** [pterm](https://github.com/pterm/pterm) mit [atomicgo/cursor](https://github.com/atomicgo/cursor), [atomicgo/keyboard](https://github.com/atomicgo/keyboard) und [atomicgo/schedule](https://github.com/atomicgo/schedule), [gookit/color](https://github.com/gookit/color), [lithammer/fuzzysearch](https://github.com/lithammer/fuzzysearch), [mattn/go-runewidth](https://github.com/mattn/go-runewidth), [rivo/uniseg](https://github.com/rivo/uniseg), [xo/terminfo](https://github.com/xo/terminfo)
- **Apache-Lizenz 2.0:** [containerd/console](https://github.com/containerd/console)
- **BSD 3-Clause-Lizenz:** die [Go-Standardbibliothek](https://go.dev/LICENSE) und [golang.org/x/sys](https://github.com/golang/sys), [x/term](https://github.com/golang/term), [x/text](https://github.com/golang/text)

Die Copyright-Hinweise und vollständigen Lizenztexte stehen in den oben verlinkten Repositories.

---

## 💬 Rückmeldung, Unterstützung und Haftung

[Schreib ein Issue](../../issues) bei Fehlern, Fragen oder einfach für ein „läuft, danke“, mit `-debug` bekommst du mehr Details. Wenn es dir Zeit gespart hat, kannst du mir [auf Ko-fi einen Kaffee spendieren](https://ko-fi.com/burnersen). ☕

Bereitgestellt wie es ist, ohne jede Gewähr, auf eigene Gefahr. Soweit das Gesetz es erlaubt, haftet der Autor nicht für Schäden oder Datenverlust. Siehe Abschnitte 15 und 16 der [Lizenz](LICENSE).
