<div align="center">

# 🎬 NVENCForge

**English** · [Deutsch](README.de.md)

### Drop a video, get it back smaller: quality-tuned GPU encoding, drag-and-drop.

**H.265 / AV1 NVENC batch encoder with a DaVinci Resolve workflow and lossless split/join, for Windows.**
HDR-aware. Resilient. DaVinci-Resolve-ready. One EXE.

*⚙️ Encoding uses an NVIDIA GPU with NVENC when you have one — or `-cpu` to encode on the processor instead, which works on **any** PC (as do the DaVinci Resolve, split and join tools).*

*Powered by FFmpeg, which does the actual encoding. NVENCForge is the automation, validation and safety layer around it.*

[![Windows x64](https://img.shields.io/badge/Windows-10%2F11%20x64-0078D6?logo=windows)](#-requirements)
[![NVIDIA NVENC](https://img.shields.io/badge/GPU-NVIDIA%20NVENC-76B900?logo=nvidia)](#-requirements)
[![AV1 Ready](https://img.shields.io/badge/AV1-RTX%2040%2B-orange)](TECHNICAL.md#av1-depth)
[![Written in Go](https://img.shields.io/badge/Made%20with-Go-00ADD8?logo=go)](TECHNICAL.md#building)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue)](#-license)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Download the latest release](https://github.com/burnersen/NVENCForge/releases/latest)** · **[🌐 Website](https://tech.burnersen.de/en/tools/nvencforge-en/)** · **[🔏 Code signing policy](CODE_SIGNING.md)** · **[☕ Buy me a coffee](https://ko-fi.com/burnersen)**

<sub>🇩🇪 Auf Deutsch: [tech.burnersen.de/tools/nvencforge](https://tech.burnersen.de/tools/nvencforge/)</sub>

*Free for everyone, at home or at work — open source under the [GPLv3](#-license).*

<img src=".github/screenshot.png" alt="NVENCForge converting a 1080p clip: Auto-CQ measures three sample windows, settles on CQ 32 for a VMAF target of 95.5, and the 263 MB source is heading for about 154 MB - 41 percent smaller" width="840">

</div>

> 💜 Happy with NVENCForge? A ⭐ on GitHub helps it qualify for free code signing, which makes the Windows warning go away for everyone.

> 🖥️ **Rather click than type?** [NVENCForgeGUI](https://github.com/burnersen/NVENCForgeGUI) is a desktop window around this converter: drag videos in, watch the progress, done.

> ⚠️ Free hobby software without warranty, use at your own risk. Re-encoding is lossy: keep independent backups of anything irreplaceable.

## ⚡ 30 seconds, no manual

1. Download `NVENCForge.exe`, a single file with nothing to install.
2. Drag a video (or a whole folder) onto it.
3. Done. The smaller H.265 file lands in `output`, the original waits untouched in `originals`.

FFmpeg is fetched automatically on first run.

## ✨ What it does

- 🎚️ **Auto-CQ:** measures the right quality level for each file with VMAF instead of guessing. Bulky files often come out 20 to 80 % smaller.
- 🎯 **Never bigger:** if a file would not get at least 7 % smaller, it is repackaged losslessly instead of re-encoded.
- 🌈 **HDR-aware**, 4K decoded and scaled on the GPU, bit-identical.
- 🛡️ **Careful with your files:** originals are only moved after the output was checked, nothing is deleted or overwritten.
- 🚦 **Resilient:** stall watchdog, fallbacks for broken streams, several instances can share one batch.
- 🌍 **Clean filenames:** `Movie (2016) [BluRay] x264.mkv` → `Movie.2016.h265.mkv`.

**More modes:** `-av1` (RTX 40+), `-mp4` for iPhone and TVs, `-8bit` for older devices, `-cpu` without an NVIDIA card, `-davinci` so DaVinci Resolve gets its audio, `-split`/`-join` for lossless round-trips, `-crop` against black bars. `NVENCForge.exe -help` lists every option.

Settings live in `NVENCForge_Config.ini` next to the EXE. You don't have to touch it, the defaults are measured.

## 💻 Requirements

- Windows 10/11 x64
- For GPU encoding an NVIDIA card with 10-bit HEVC NVENC (GTX 10 series and newer), RTX 40+ for AV1. Without NVIDIA: `-cpu`.
- `-davinci`, `-split` and `-join` run on any hardware.

## 📖 More

- **[Full guide](MANUAL.md):** real measurements, every flag, the modes and the configuration explained.
- **[Technical page](TECHNICAL.md):** every config key, all safety nets, building it yourself.

## 🛡️ Windows SmartScreen / antivirus warnings

The EXE is not code-signed yet (free signing through the [SignPath Foundation](https://signpath.org) is prepared). Every release is built by GitHub Actions from this repository ([release workflow](.github/workflows/release.yml)), never on a private PC. Scan it on [VirusTotal](https://www.virustotal.com), read the source or [build it yourself](TECHNICAL.md#building). If SmartScreen blocks the start: **"More info" → "Run anyway"**.

## 📜 License

Free software under the [GPLv3](LICENSE) (`GPL-3.0-only`): free for everyone, at home or at work. Whoever passes it on must include the source under the same license. The official source is [github.com/burnersen/NVENCForge](https://github.com/burnersen/NVENCForge).

### Code signing and privacy

What is signed, who approves it and what NVENCForge sends over the network (only the FFmpeg download): [code signing policy](CODE_SIGNING.md). To uninstall, delete the folder; nothing is written to the registry.

### FFmpeg

NVENCForge does **not** bundle FFmpeg. On first run it downloads an official static build from the [BtbN FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) project (GPL-licensed) onto your machine, or you provide your own copy. FFmpeg is a separate work by the [FFmpeg project](https://ffmpeg.org) under its own license; NVENCForge invokes it as an external program. This software uses libraries from the FFmpeg project under the GPL.

### Third-party components

The exe is built with these Go libraries. Each keeps its own license, and all of them are compatible with the GPLv3:

- **MIT License:** [pterm](https://github.com/pterm/pterm) with [atomicgo/cursor](https://github.com/atomicgo/cursor), [atomicgo/keyboard](https://github.com/atomicgo/keyboard) and [atomicgo/schedule](https://github.com/atomicgo/schedule), [gookit/color](https://github.com/gookit/color), [lithammer/fuzzysearch](https://github.com/lithammer/fuzzysearch), [mattn/go-runewidth](https://github.com/mattn/go-runewidth), [rivo/uniseg](https://github.com/rivo/uniseg), [xo/terminfo](https://github.com/xo/terminfo)
- **Apache License 2.0:** [containerd/console](https://github.com/containerd/console)
- **BSD 3-Clause License:** the [Go standard library](https://go.dev/LICENSE) and [golang.org/x/sys](https://github.com/golang/sys), [x/term](https://github.com/golang/term), [x/text](https://github.com/golang/text)

Their copyright notices and full license texts are in the repositories linked above.

---

## 💬 Feedback, support and disclaimer

[Open an issue](../../issues) for bugs, questions or just a "works, thanks", run with `-debug` for details. If it saved you time, you can [buy me a coffee on Ko-fi](https://ko-fi.com/burnersen). ☕

Provided "as is", without any warranty, at your own risk. As far as the law allows, the author is not liable for damages or data loss. See sections 15 and 16 of the [license](LICENSE).
