<p align="center">
  <a href="README.md">English</a> | <b>简体中文</b> | <a href="README.pt-BR.md">Português (Brasil)</a> | <a href="README.es.md">Español</a>
</p>

# Testing Files Generator - 生成任意精确大小的真实测试文件，GUI/CLI + MCP + 文件工具
<p align="center">
  <b>关注我：</b>
  &nbsp
  <a href="https://discord.gg/bDTu8HX"><img src="https://cdn.simpleicons.org/discord/5865F2" alt="Discord" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://facebook.com/donislawdev"><img src="https://cdn.simpleicons.org/facebook/0866FF" alt="Facebook" height="26" align="absmiddle"></a>
  &nbsp
  <a href="https://x.com/donislawdev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/x/FFFFFF"><img src="https://cdn.simpleicons.org/x/000000" alt="X (Twitter)" height="26" align="absmiddle"></picture></a>
  &nbsp
  <a href="https://bsky.app/profile/donislawdev.bsky.social"><img src="https://cdn.simpleicons.org/bluesky/0285FF" alt="Bluesky" height="26" align="absmiddle"></a>
  &nbsp
 <a href="https://store.steampowered.com/developer/DonislawDev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/steam/FFFFFF"><img src="https://cdn.simpleicons.org/steam/000000" alt="Steam" height="26" align="absmiddle"></picture></a>
</p>

[![CI](https://github.com/donislawdev/TestingFilesGenerator/actions/workflows/ci.yml/badge.svg)](https://github.com/donislawdev/TestingFilesGenerator/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/donislawdev/TestingFilesGenerator?sort=semver)](https://github.com/donislawdev/TestingFilesGenerator/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/donislawdev/TestingFilesGenerator/total)](https://github.com/donislawdev/TestingFilesGenerator/releases)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6)
![Platform: Linux](https://img.shields.io/badge/platform-Linux-FCC624)
![Platform: macOS](https://img.shields.io/badge/platform-macOS-000000)

**Testing Files Generator** 是为 QA 工程师和开发者准备的工具，适合需要用真实文件做测试的场合：上传表单、解析器，以及任何会接收文件并对文件有要求的程序。你从 46 种格式中选一种，再给出想要的大小，得到的就**正好是那样**：要一个 10 MB 的 PDF，就会得到一个阅读器能打开、一个字节都不差的 10 MB PDF。每次运行还会留下一份清单，写明**你的系统应该如何处理每个文件**，而这正是其他生成器留给你自己去做的部分。GUI + CLI

⭐ **如果它帮你省了时间，请点一颗星**。下一个需要它的测试人员就是这样发现它的。

## ⚡ 它能做什么

- **精确大小**：要 10485761 字节，得到的就正好是这么多。
- **46 种真实格式**：PDF、DOCX、PNG、ZIP、MP4、DICOM、Parquet 等，每个文件都能在对应的软件中打开。
- **每种格式都可设置**：一共 293 项设置：页数、像素、行数、JPEG 质量、PDF 密码和表单、压缩包里的内容。
- **故意损坏文件**：被截断、被覆盖、末尾带垃圾数据，或者 PDF 的某一部分损坏。
- **从预设开始**：现成的文件组，适用于大小限制、上传表单、文件名、文本编码、PDF 和表格导入。
- **帮助你的 AI 助手 (MCP)**：在你允许之后，Claude、Copilot、Codex 等可以通过本地 MCP 服务器替你生成文件。
- **测试你的 API**：为 curl、Postman、Bruno、k6 和 JMeter 准备好的请求，会上传文件并检查响应。
- **围绕限制测试**：少一个字节、正好等于限制、多一个字节。
- **说明应该发生什么**：每次运行的清单都会说明你的系统应该接受哪些文件、拒绝哪些文件。
- **尝试棘手的文件名**：空格、表情符号、其他文字、超长的名称，以及伪装成另一个文件的名称。
- **一个配方装下整套测试文件**：提交一个小小的 YAML 文件，而不是文件本身。配方和种子相同，在任何机器上字节都相同。
- **适合测试和 CI**：支持 pytest、Playwright、Vitest、Docker 和 GitHub Actions，带有退出码和 JSON 输出。
- **超大文件，或成千上万个小文件**：一次运行就能生成一个 20 GB 的日志，或 10,000 个格式和大小各不相同的文件。
- **缩小照片**：小于你设定的大小，或者在看不出差别的前提下尽可能小。原图保持不变。
- **检查你已有的文件**：查找重复文件、比较校验和，并查看压缩包能否安全解压。
- **窗口或命令行**：两者生成的文件相同。窗口支持 19 种语言，还能把你的设置复制成命令。
- **运行后检查和清理**：`tfg verify` 会列出每个被改动或丢失的文件，`tfg cleanup` 只删除它生成的文件。
- **离线且免费**：没有账号，没有遥测，基于 GPL-3.0 开源。

![Testing Files Generator 的桌面窗口，先是格式列表和 PDF 设置，接着 size-boundaries 和 filename-handling 预设把文件写入旁边打开的文件夹，最后是工具列表](.github/tfg-in-work.gif)

![本页顶部的 Star 按钮，光标正在点击它](.github/star-the-repo.gif)

## 🧭 目录

这份 README 同时也是使用手册。分隔线以上是简短版本，以下是完整参考。

- [它能做什么](#-它能做什么)
- [安装](#-安装)
- [快速开始](#-快速开始)
- [可以生成的格式](#-可以生成的格式)
- [预设](#-预设)
- [它解决的问题](#-它解决的问题)
- [它有什么不同](#-它有什么不同)
- [参考](#参考)
  - [命令](#️-命令)
  - [配方](#-配方)
  - [格式详解](#-格式详解)
  - [清单](#-清单)
  - [桌面窗口](#️-桌面窗口)
  - [AI 助手 (MCP)](#-ai-助手-mcp)
  - [在 CI 中使用](#️-在-ci-中使用)
  - [常见问题](#-常见问题)
  - [目前的进展](#-目前的进展)
  - [生成的文件里一切都是虚构的](#-生成的文件里一切都是虚构的)
  - [许可证](#-许可证)

## 📦 安装

**下载二进制文件**。从[发布页面](https://github.com/donislawdev/TestingFilesGenerator/releases)下载适合你系统的压缩包，解压后运行即可。`tfg` 是命令行，`tfg-gui` 是桌面窗口。Windows 和 macOS 的下载包已签名，启动时不会出现未知开发者的警告。Linux 的没有签名，因为桌面 Linux 没有与之对应的签名机制。

**用 Windows 安装程序**。同一页面上的 `.msi` 会为电脑上的所有账户安装窗口和命令行，把 `tfg` 加入 `PATH`，并把窗口放进开始菜单。安装时需要管理员权限。

**在 Windows 上用 winget 或 Chocolatey**。窗口和命令行是两个软件包，按需安装其中一个，或者两个都装：

| | 窗口 `tfg-gui` | 命令行 `tfg` |
|---|---|---|
| winget | `winget install DonislawDev.TestingFilesGenerator` | `winget install DonislawDev.TestingFilesGenerator.CLI` |
| Chocolatey | `choco install testing-files-generator` | `choco install testing-files-generator-cli` |

这两个目录都会审核每个版本，因此新版本可能要过几天才会出现在那里。

**用 Docker**。命令行也有 Linux 镜像，支持 x64 和 Arm。镜像里只有发布包中的程序，没有别的东西，运行时也不需要网络：

```
docker run --rm --network none -v "${PWD}:/work" ghcr.io/donislawdev/tfg:1.0.0 generate --format pdf --size 1mb
```

文件会写到当前文件夹。在 Linux 上请加上 `--user "$(id -u):$(id -g)"`，这样镜像才有权写入，文件也归你所有。在 Windows 的 Git Bash 中，请在 `docker` 前面加上 `MSYS_NO_PATHCONV=1`，否则 Git Bash 会把 `/work` 变成 Windows 路径，文件夹就不会被挂载。如果没有挂载文件夹，运行会以退出码 5 结束，而不会写出那些随容器一起消失的文件。

**用 npm，适合 Node 中的测试**。[testing-files-generator](npm/testing-files-generator/README.md) 包为 Playwright、Vitest 和 `node:test` 提供一组生成好的文件，并说明被测系统应该如何处理每个文件，还会为你的系统安装同一版本的 `tfg`：

```
npm install --save-dev testing-files-generator
npx tfg version
```

它支持 x64 和 Arm 上的 Windows 与 Linux，以及 Apple 芯片上的 macOS。

**用 pip，适合 Python 中的测试**。[testing-files-generator](python/testing-files-generator/README.md) 包为 pytest 和 unittest 提供一组生成好的文件，并说明被测系统应该如何处理每个文件，还会为你的系统安装同一版本的 `tfg`。pytest 会自动找到它的插件：

```
pip install testing-files-generator
tfg version
```

如果找不到 `tfg`，说明 pip 存放程序的文件夹不在你的 `PATH` 中，这时 `python -m testing_files_generator version` 运行的是同一个 tfg。

它支持 x64 和 Arm 上的 Windows 与 Linux（包括 Alpine），以及 Apple 芯片上的 macOS。也可以用 uv 安装。

**从源代码构建**。需要 Go 1.27.5 或更新版本，除此之外什么都不需要：

```
git clone https://github.com/donislawdev/TestingFilesGenerator
cd TestingFilesGenerator
go build -tags "$(cat .github/build-tags)" ./cmd/tfg
```

**构建标签不是可选项**。AVIF 编码器有一条汇编路径会读到缓冲区末尾之外，遇到某些图片尺寸时会让进程崩溃，而这个标签会关闭它。不带标签就无法编译，并且会有提示说明。两种情况下生成的文件是一样的。

**在 ARM 电脑上**，例如 Apple 芯片的 Mac，请在命令中加上 `-gcflags="$(cat .github/build-gcflags)"`，下载包就是这样构建的。不加的话，少数 JPEG XL 文件会与在其他机器上生成的不同。

Go 无法直接从本仓库的地址安装程序，因为源代码里带有一个库的自有副本。请按上面的方式克隆。

桌面窗口是另一个二进制文件，`go build -tags "$(cat .github/build-tags)" ./cmd/tfg-gui`。它通过 OpenGL 绘制，并且要经由 C 调用，所以需要 C 编译器，并在每个系统上本地构建。没有编译器也能构建出来，但启动时它会说明里面没有窗口，所有功能都在命令行中。

窗口需要 OpenGL 2.1 才能绘制。在 Windows 上，压缩包附带一个软件渲染器，供图形驱动程序不支持它的电脑使用，也就是 `tfg-gui.exe` 旁边 `opengl` 文件夹中的 Mesa llvmpipe。驱动程序拒绝时，窗口会自动使用它，例如没有 3D 加速的虚拟机、远程桌面或服务器。这样绘制会慢一些，“关于”界面也会说明这一点。在有驱动程序的电脑上，除非你要求，否则不会用到这个文件夹：`tfg-gui --software-gl` 会在任何 Windows 电脑上加载这个渲染器，这样就能看到窗口在没有驱动程序的电脑上是什么样子。请把该文件夹保留在程序旁边：既没有它也没有驱动程序时，窗口会在对话框和标准错误中说明它找过什么，并以退出码 1 结束。Linux 系统自带 Mesa，macOS 也从不缺少图形工具包所需的东西，所以那里没有附带类似的文件，这个选项在那里只会说明情况，不改变任何东西。命令行不需要图形驱动程序，窗口能做的它都能做。

## 🚀 快速开始

**1. 生成一个文件**。一个正好两兆字节的 PNG：

```
tfg generate --format png --size 2mb --out ./out
```

**2. 生成大量文件**。一万个日志文件，每个大小为一到八 KB，具体由种子决定，所以明天得到的还是同一组文件。**请给每次运行单独一个文件夹**，因为清单是一次运行写了什么的唯一记录，工具拒绝用第二份清单覆盖它：

```
tfg generate --format log --size-range 1kb-8kb --count 10000 --out ./logs
```

**3. 检查文件，然后删除它们**。

```
tfg verify ./logs/manifest.json
tfg cleanup ./logs/manifest.json --yes
```

```
logs matches ./logs/manifest.json: 10000 files checked
```

**4. 为网页生成占位图**。六张 1200 x 630 的图片，上面写着 `Hero 1` 到 `Hero 6`，每张都尽可能小：

```
tfg generate --format png --size smallest --count 6 --set content=placeholder --set width=1200 --set height=630 --set "text=Hero {index}" --out ./hero
```

**大小按 1024 进位计算**，和文件管理器一样，所以 `2mb` 就是 2097152 字节。也可以直接写字节数：`--size 2097152`。

## 📁 可以生成的格式

每一个都是**该格式的真实文件**，能在对应的软件中打开，大小也正好是你要的：

| 类别 | 格式 |
|---|---|
| 📄 **文档** | `pdf`、`docx` (Word)、`xlsx` (Excel)、`pptx` (PowerPoint)、`rtf` (Rich Text Format) |
| 🖼️ **图片** | `png`、`jpg`、`bmp`、`gif`、`ico`、`svg`、`tiff`、`webp`、`avif`、`jxl` |
| 🩻 **医学影像** | `dicom`（CT、MR、X 光、超声以及屏幕图像），每个文件中的患者都是虚构的 |
| 📝 **文本与标记** | `txt`、`md`、`csv`、`json`、`xml`、`html`、`log` |
| ⚙️ **配置** | `yaml`、`toml`、`ini`、`env`（`.env` 文件中的变量） |
| 📜 **脚本** | `ps1` (PowerShell)，每个脚本只读取写在其中的订单并输出汇总，因此可以放心运行 |
| 🗺️ **地图** | `geojson` (RFC 7946) |
| ✉️ **邮件** | `eml`（带 MIME 的 RFC 5322，附有真实文件） |
| 📅 **日历与联系人** | `ics`（iCalendar 事件和任务）、`vcf`（vCard 2.1、3.0 和 4.0） |
| 💬 **字幕** | `srt` |
| 🏦 **银行文件** | `mt940`（SWIFT MT940 账户对账单）、`elixir0`（波兰 Elixir-0 付款指令）、`nacha`（美国 ACH 付款），其中的银行全是虚构的，但号码仍能通过程序所做的校验 |
| 📊 **数据表** | `parquet` (Apache Parquet) |
| 🧬 **测序读段** | `fastq` |
| 📡 **遥测数据** | `otlp`（OTLP JSON 形式的 OpenTelemetry 链路、日志和指标） |
| 📤 **请求正文** | `multipart`（包含真实文件的表单上传，与浏览器发送的一样）、`json-base64`（JSON 中以 base64 携带的一个真实文件），文件就是整个请求正文，所以它的大小就是服务器限制所计算的大小 |
| 🗜️ **压缩包** | `zip`、`targz` (`.tar.gz`) |
| 🔊 **音频** | `wav` |
| 🎞️ **视频** | `webm`、`mp4`（都是 AV1，没有声音） |

接下来会支持：`7z`、`mp3`。

大多数格式都有自己的设置，例如图片尺寸、JPEG 质量、PDF 页数、电子表格的行数和列数、压缩包里的内容。请看[各格式的设置](#各格式的设置)。

## 🧪 预设

预设是一组现成的文件，回答一个常见的测试问题，这样你就不必自己设计这组文件。其中每个文件都说明自己的用途，清单则说明你的系统应该如何响应它：

| 预设 | 它回答的问题 |
|---|---|
| `empty-and-minimal` | 一个有效且小到格式允许极限的文件能通过吗？ |
| `filename-handling` | 我的系统能保存、显示并返回它没有预料到的文件名吗？ |
| `pdf-intake` | 我的系统能处理人们实际发送的 PDF 吗？ |
| `picture-sizes` | 我的系统能接收屏幕和平台所用尺寸的图片吗？ |
| `server-limits` | 我的服务器会在请求超过规定的上限时拒绝它吗，会把包裹文件的表单也算进去吗？ |
| `size-boundaries` | 大小上限是否恰好在规定的数值处生效？ |
| `tabular-import` | 我的表格导入能应付真实工具导出的内容吗？ |
| `text-encoding` | 我的读取程序知道文件的编码吗，还是在猜？ |
| `upload-validation` | 我的上传表单会接受该接受的文件，并拒绝其余的文件吗？ |

```
tfg preset show size-boundaries
tfg generate --preset size-boundaries --limit 10mb --out ./limits
```

`show` 会在生成之前告诉你这组文件要占用多少空间，如果某个数字只是我们给的示例值而不是你的限制，它也会直接说明。预设的背后就是普通的配方：`tfg preset eject size-boundaries` 会输出配方，你可以在它的基础上修改。窗口的“预设”界面提供同样的预设。

## 🤔 它解决的问题

你在测试一个接收用户文件的软件，迟早会需要：

- 一个**正好** 10 MB 的 PDF，用来确认上传限制是不是真的有效
- 这个限制前后的三个文件，用来发现差一个字节的错误
- 10,000 个日志文件，用来看文件夹很大时夜间任务会怎样
- 一个真正装有 200 个文档的 ZIP，而不是只有扩展名正确的空壳
- 一个 4 GB 的文件，但不必在仓库里存放一个 4 GB 的文件
- 在你的笔记本和构建服务器上逐字节**相同**的 fixture

手工做一个这样的文件很容易。繁琐的是反复地做，大小要精确，格式还要能在真实的软件中打开，而本工具替你完成的正是这一部分。

**适合谁使用**：QA 工程师、测试自动化人员，以及代码背后有上传表单、导入流程、解析器或存储配额的任何人。

## ⭐ 它有什么不同

其他生成器到字节为止。它们交给你一个文件夹，而每个文件要证明什么，仍然得由你来决定。

本工具回答的是你的测试真正在问的问题：**这个文件到达时应该发生什么？**

每次运行都会在文件旁边写一份 `manifest.json`，它是一份简单的列表，列出生成的所有文件，并为每一项写明预期。假设你的上传接口允许 1 MB，就要正好落在这条线上的三个文件：

```
tfg generate --preset size-boundaries --limit 1mb --spread 1B --format pdf --out ./edges
```

| 文件 | 字节 | 你的系统应该 | 因为 |
|---|---|---|---|
| `1mb_under_1b.pdf` | 1048575 | **接受** | 它在限制之内 |
| `1mb_at_limit.pdf` | 1048576 | **接受** | 等于限制是允许的 |
| `1mb_over_1b.pdf` | 1048577 | **拒绝** | `size_limit` |

三个文件，三个不同的答案，而且机器可以读取。你的测试读取清单即可，不必手写断言：

```python
import json
import os

directory = "edges"
manifest = json.load(open(os.path.join(directory, "manifest.json")))

for entry in manifest["files"]:
    response = upload(os.path.join(directory, entry["path"]))
    outcome = entry["expected"]["outcome"]
    if outcome == "accept":
        assert response.ok, entry["path"]
    elif outcome == "reject":
        assert not response.ok, entry["path"]
```

用预设运行时还会写出 `manifest.instructions.md`，内容相同，但是供人阅读：每个文件、你的系统应该如何处理它，以及它为什么在这组文件里。

如果正确答案确实取决于你自己的规则，清单会写 `unspecified`，而不是编造一个答案。靠猜测的生成器会造成虚假的失败，而总是误报的测试最后会被关掉。

---

# 参考

工具的全部功能，都在这里。

## 🎛️ 命令

```
tfg generate    produce files, from a recipe or from flags
tfg validate    check a recipe and write nothing
tfg verify      check a folder against a manifest
tfg cleanup     remove the files a manifest lists
tfg recipe fmt  print a recipe in its settled shape
tfg preset      build a set of files from a named test question
tfg formats     list the formats this build supports
tfg damage      list the ways this build can break a file on purpose
tfg tool        small things to do with files you already have
tfg mcp         let an AI assistant plan and make files
tfg version     print the tool version
tfg license     print the licence and what it means for generated files
```

### `tfg generate`

```
tfg generate <recipe.yaml> [flags]      settings come from the file
tfg generate --format txt --size 1mb    settings come from the flags
```

| 选项 | 作用 |
|---|---|
| `--format <id>` | 文件的格式，例如 `txt` |
| `--size <size>` | 每个文件的精确大小，例如 `10mb` 或直接写字节数。`smallest` 会按你设置的 `width` 和 `height` 让每张图片尽可能小 |
| `--size-range <a-b>` | 每个文件从一个范围中取大小，例如 `1kb-8kb`。取值由种子决定 |
| `--boundary <size>` | 围绕一个限制的三个文件：少一个字节、等于限制、多一个字节 |
| `--count <n>` | 生成多少个文件。默认为 `1` |
| `--id <name>` | 批次的 id。文件内容由它和种子决定，所以换一个 id 就会得到不同的文件。默认为 `files` |
| `--name <template>` | 名称模板，例如 `invoice_{index:04}.txt` |
| `--send-as <name>` | 把文件交给你的系统时使用的名称，用于任何磁盘都无法保存的名称，例如 `../climbed_out.jpg`。文件保留自己的名称，这个名称写在清单里 |
| `--out <dir>` | 写入的文件夹。默认为 `.` |
| `--number-if-taken` | 当 `--out` 中已有先前的运行时，把这次运行放在它旁边：本次运行的每个名称，包括清单的名称，都会加上 `-2` 这样的编号，已有的内容不会改变。不加此选项时，这样的运行会被拒绝，退出码为 `5`。如果加上编号后名称超出文件名的长度限制，也会以同样的退出码拒绝 |
| `--replace-last-run` | 当 `--out` 中已有运行时，先删除其中最新一次运行的文件，再把它们的名称用于本次运行，因此同一条命令会再次得到相同的名称。只会删除那次运行生成且之后没有人改动过的文件。如果其中有文件被改动过，或因被其他程序打开而系统不允许删除，则不会删除任何文件，本次运行会被拒绝，退出码为 `5`。在没有先前运行的文件夹中，此选项不起作用 |
| `--seed <n>` | 决定本次运行每个字节的数字。种子相同，文件就相同 |
| `--set <k>=<v>` | 一项格式设置，可重复使用：`--set width=1920 --set height=1080` |
| `--damage <name>` | 故意损坏文件，可重复使用，按顺序执行。运行 `tfg damage` 查看列表 |
| `--expected <outcome>` | `accept`、`reject`、`sanitize` 或 `unspecified` |
| `--expected-reason <r>` | 为什么是这个结果，取自下面的固定列表 |
| `--preset <id>` | 生成某个测试问题所需的一组文件 |
| `--clean` | 不在每个文件中写入说明内容的标签 |
| `--dry-run` | 只计算并显示，不写入任何东西 |
| `--json` | 把清单写到标准输出 |
| `--memory <m>` | 本次运行可以使用多少内存：`auto`（默认值，即这台电脑分给本程序的内存的一半）、`8gb` 这样的大小，或表示不设限制的 `off`。图片会等到有空间时再处理，而不是同时全部放进内存，超过此数值的计划会在写入任何内容之前被拒绝。运行接近这个数值时，程序会更频繁地释放内存，因此会变慢。需要更多内存的运行仍然能得到内存。使用 `auto` 时，不超过 2.0 GB 的计划永远不会被拒绝。也可用于 `validate` 和 `preset show` |

### `tfg validate`

```
tfg validate <recipe.yaml> [--json] [--memory <m>]
```

检查配方，不写入任何内容。它会一次报告**所有**问题，而不是只报告第一个，并且每个问题都指明是哪项设置。它还会输出配方规范形式的哈希值，也就是写入清单的那个哈希值。

### `tfg verify`

```
tfg verify <manifest.json> [--against <dir>] [--json]
```

报告缺失的文件、没有人要求的文件，以及内容发生变化的文件。`--against` 用来指定另一个文件夹，默认检查清单所在的文件夹。

### `tfg cleanup`

```
tfg cleanup <manifest.json> [--yes] [--force] [--with-manifest] [--against <dir>] [--json]
```

只删除清单列出的内容，**其他一概不动**。不加 `--yes` 时什么都不删除，只显示将要删除的内容。写入之后内容有变化的文件会原样保留并报告出来，因为它可能不是我们的文件，加上 `--force` 才会一并删除。`--with-manifest` 会在清单列出的文件全部删除之后，把清单和旁边的说明文件也删除。不加 `--yes` 时显示的列表中也包括它们。

### `tfg recipe fmt`

```
tfg recipe fmt <recipe.yaml> [-w] [--check]
```

输出配方的规范形式，并保留注释。`-w` 把它写回文件，`--check` 不输出任何内容，如果排版不规范就以退出码 `3` 结束，适合用在 pre-commit 钩子中。它不判断配方是否**有效**，那是 `tfg validate` 的工作。

### `tfg preset`

```
tfg preset list [--json]              what this build offers
tfg preset show <id> [--json]         what it takes and what it would produce
tfg preset eject <id> -o my.yaml      the recipe it stands for, to edit
```

`-o` 会把配方逐字节写成与输出相同的内容，如果文件已经存在则拒绝写入。`tfg preset eject <id> > my.yaml` 在 cmd、bash 和 PowerShell 7 中效果相同。Windows PowerShell 5.1 会把它存成 UTF-16，而 `tfg` 拒绝读取这种编码，所以在那里请使用 `-o`。

### `tfg formats`

```
tfg formats [--json]     every format, with fidelity, determinism and smallest size
tfg formats <id>         what a single format accepts
```

### `tfg tool`

```
tfg tool list [--json]                          the tools this build has
tfg tool show <id> [--json]                     what one tool works on and takes
tfg tool checksum <file> [--algorithm sha256] [--expected <checksum>] [--json]
tfg tool checksum-write <folder> [--algorithm sha256] [--json]
tfg tool checksum-check <checksum_file> [--json]
tfg tool archive-scan <archive> [--unpacked_limit <size>] [--json]
tfg tool duplicates <folders>... [--kind all] [--at_least <size>] [--hidden skip] [--json]
tfg tool photo-fit <photos>... [--limit <size>] [--longest_side <px>] [--save_as same] [--json]
tfg tool api-requests <manifest> --url <address> [--target curl] [--method POST] [--json]
tfg tool api-judge <manifest> <results> [--json]
```

除了生成器，还有一些处理你已有文件的小工具。每个工具也都在窗口的“工具”标签页中，设置相同。第一个工具计算文件的校验和，支持 md5、sha1、sha256、sha512 和 crc32，不指定时使用 sha256，并把它与你拿到的校验和比较，根据长度判断是哪种算法。校验和不一致时以退出码 7 结束，与 `tfg verify` 相同。crc32 是 ZIP 和 PNG 使用的那种，不是 `cksum` 输出的那种。

`checksum-write` 把文件夹中每个文件的校验和写入旁边的 SHA256SUMS，字节与 `sha256sum` 写出的相同，并且从不覆盖已有的文件。`checksum-check` 在校验和文件所在的文件夹中检查它列出的每个文件。没有列出的文件不会查看，与 `sha256sum -c` 相同，而指向该文件夹之外的路径会被拒绝，不会读取。

`archive-scan` 不解压就能查看 ZIP、TAR、TAR.GZ 或 gzip 文件，并说明解压它是否安全：没有条目写到文件夹之外，没有链接，没有设备文件，没有两个名称落到同一个文件上，没有系统无法写入的名称，没有专门用来撑爆磁盘的内容，也没有损坏。被称为 zip slip 和 zip bomb 的陷阱都包括在内。里面嵌套的压缩包，例如 ZIP 中的 ZIP、WAR 中的 JAR、TAR 中的 DOCX，也会以同样的方式在内存中读取，最深 16 层。其中任何一个有陷阱，整个压缩包就有陷阱，因为会解压全部内容的程序也会解压它们。内部的压缩包如果大于 256 MB，或者大于外层压缩包占用内存后的剩余额度，或者是本工具不读取的类型，就会报告为未检查。`--unpacked_limit 500mb` 还会报告解压后超过这个大小的压缩包，内部的压缩包也计算在内。安全时以退出码 0 结束，发现任何问题则以 7 结束。报告对每类问题列出 100 条，其余只计数，而且无论压缩包里有什么，工具占用的内存都有上限。

`duplicates` 会查看各个文件夹，显示内容完全相同的文件，不管它们叫什么名字，并给出副本占用的空间。整个文件夹出现两次时只占一行。它只读取，所以是否删除副本由你决定。隐藏文件、链接、空文件和只存在于云端的文件会被略过并计数。无法读取的文件会列出名称，此时运行以退出码 8 结束。`--kind pictures` 只查看图片，`--at_least 1mb` 只显示占用空间较大的副本。在 Mac 上，用 Finder 创建的副本可能与原文件共享空间，所以删除它释放的空间可能比表格显示的少。

`photo-fit` 为每张照片写一份更小的副本，原照片保持不变。`holiday.jpg` 的副本是旁边的 `holiday-smaller.jpg`，整个文件夹的副本则放进该文件夹中的 `smaller`。名称已被占用时会加上编号，例如 `smaller-2`。不做任何设置时，每份副本都会在看不出差别的前提下尽可能小。`--limit 2mb` 让每份副本都小于指定大小，适合拒绝更大文件的表单或邮箱，`--longest_side 1920` 让较长的一边不超过这个像素数。它读取 JPG、PNG、WebP、AVIF、JPEG XL、TIFF、BMP 和 GIF，写出 JPG、PNG、AVIF 或 JPEG XL，用 `--save_as` 选择。副本不包含位置、日期或相机信息。HEIC、相机 RAW 和 HDR 照片，以及包含多张图片的文件会被拒绝，并说明可以怎么做。无法读取的照片会列出名称，此时运行以退出码 8 结束。任何内容都不会离开你的电脑。

`api-requests` 写出把清单中的文件发送到你的 API 的请求，适用于 curl、Postman、Bruno、k6 或 JMeter。它自己不发送任何东西，地址也只会写进它生成的内容里：一个文件，或者对 Bruno 来说是一个文件夹，每个请求一个文件。它会输出运行这些请求的命令。磁盘上已经不存在的文件，或者所选工具无法发送的文件，会被略过并列出名称。

使用默认的 `--method POST` 时，每个文件放在表单字段 `file` 中，名称取自清单，`--field` 可以指定另一个字段。使用 `--method PUT` 时，正文就是文件本身。`multipart` 和 `json-base64` 格式的文件本身就是完整的请求正文，所以无论用哪种方法都原样发送。

状态码 2xx 表示文件被接受，400、413、415 或 422 表示文件被拒绝。可以用 `--accept` 和 `--reject` 更改。401、403、404、429 和 5xx 属于失败，并会指出原因，因为它们并没有说明文件本身如何。如果清单把某个文件的答案留给你的应用规则，该文件会照常发送但不检查，并列为未判定。

使用 `--auth bearer` 时，请求在运行时从环境变量 `TFG_API_TOKEN` 读取令牌，令牌绝不会写进本工具生成的内容。Newman 和 Bruno 通过各自的命令行接收它，写法是 `--env-var TFG_API_TOKEN=<token>`。

Postman、Bruno、k6 和 JMeter 会在各自的报告中检查每个响应。使用 curl 和 k6 时，请保存它们的输出并交给 `api-judge`，同时使用相同的 `--accept` 和 `--reject`。如果有文件没有得到清单预期的响应，它会以退出码 7 结束。

### `tfg damage`

```
tfg damage [--json]      every damage, with the smallest file it takes and its settings
tfg damage <id>          what one damage does to the bytes, what it takes, and where the
                         outcome depends on your system
```

损坏后的文件大小仍然**正好**是你要的大小。这是上传校验会问的第三个问题，也就是文件能不能打开。在有损坏功能之前，本工具写出的每个文件按定义都是完好的。有三种损坏适用于所有格式：

| 损坏方式 | 作用 |
|---|---|
| `zero-head` | 用零覆盖开头的字节（`bytes`，不指定时为 8） |
| `truncate` | 截掉末尾，就像上传中断后留下的文件（`missing`，缺失部分占整个文件的百分比，不指定时为 50） |
| `append-junk` | 在末尾之后写入随机字节（`bytes`，不指定时为 64） |

另外五种只破坏 PDF 结构中的一个部分，其他一概不改，所以文件大小和其余字节都保持不变：

| 损坏方式 | 作用 |
|---|---|
| `pdf-xref-offsets` | 把交叉引用表中的每个条目向后移动一个字节 |
| `pdf-startxref` | 让 startxref 行指向文件开头，而那里并没有交叉引用表 |
| `pdf-eof-marker` | 把结尾的 `%%EOF` 改成 `%%EOX` |
| `pdf-stream-length` | 让第一个流声明的长度变成错误的 |
| `pdf-missing-pages` | 让目录指向文件中并不存在的页面树 |

它们只适用于 PDF 文件。`tfg damage` 会在每一种下面输出 `Only for: pdf`，`tfg damage --json` 则带有 `formats`。如果对其他格式使用这些损坏方式，运行会在写入任何内容之前被拒绝，损坏来自 `--damage` 时退出码为 4，来自配方时为 3。窗口中的损坏列表只显示所选格式支持的损坏方式。PDF 阅读器会重建损坏的交叉引用表，也能读取没有 `%%EOF` 的文件，所以对前四种，清单会说明结果取决于你的系统。所有阅读器都会拒绝没有页面的 PDF，所以对 `pdf-missing-pages`，清单预期的是拒绝。

如果损坏违反了格式的规则，清单会明确记录该文件预期被拒绝。如果各个阅读器的做法不一，例如被截断的文本仍然是文本，大多数查看器会忽略 PNG 末尾之后的字节，清单就会把结果写成 `unspecified`，说明它取决于你的系统，在 `policy_options` 中给出两种答案，并在 `detail` 中说明原因。`tfg damage <id>` 会列出这些格式，`tfg damage --json` 则以 `policy_dependent` 给出。带有 `settings` 的条目只适用于用这些值生成的文件，带有 `damage_settings` 的条目只适用于损坏方式本身的这些值：程序不会查看 Parquet 文件的前四个字节，所以 `zero-head:bytes=4` 取决于你的系统，而更多的零总是会被拒绝。

通过 `tfg generate --damage <id>` 使用它们，可以重复使用，按给出的顺序执行，也可以在配方中使用批次的 `damage` 键：

```
tfg generate --format png --size 20kb --count 10 --damage zero-head:bytes=16 --out ./zero-head-16
tfg generate --format zip --size 5mb --damage truncate:missing=30 --out ./cut
```

在配方中，损坏方式可以只写名称，也可以把名称写在 `type` 下，并把设置写在旁边：

```yaml
targets:
  - id: cut
    format: zip
    size: 5mb
    damage:
      - type: truncate
        missing: 30
```

损坏后的文件会在标签中写明损坏方式，旁边是它在磁盘上的大小：`tfg - txt - 10485760 B - damage truncate:missing=50 - seed c2a547b2`。因此，两份截断比例不同的文本从第一行就能区分，尽管后面的文字是一样的。图片或视频绘制的标签不包含大小，即 `tfg - png - damage zero-head:bytes=16 - seed c2a547b2`，所以宽度和高度相同的图片，无论你要多大的文件，画面都是一样的。损坏方式很多时，标签只写出前几种以及另外还有多少种，清单则会全部列出。标签仍然是在损坏之前写入的，所以损坏可能会覆盖它，清单也不保证标签还在。

`truncate` 从内容中去掉的百分比与从文件中去掉的相同：`missing=50` 大约会留下 PNG 图片的上半部分、WAV 声音的一半，或文本的一半行数，就像上传中断那样。只有几千字节的文件截掉 1% 或 2% 时，内容的损失可能比这更少，如果截断处落在格式放在内容之后的部分，例如 ZIP 的文件列表，内容甚至可能毫无损失。清单会说明每次截断落在哪里：`truncate` 条目带有 `cut`，其中有 `in`（`content`、`padding`、`structure` 或 `end`）和 `content_kept_bytes`，在能够得知整个文件内容长度时还有 `content_bytes`。落在填充数据中的截断还会带有 `cut_in_padding` 备注。

一种损坏可用于多小的文件，取决于它的设置，所以这一列是按默认值测得的。如果要求更小的大小，运行会在写入任何内容之前被拒绝，并给出一个可行的大小。超出允许范围的设置，例如 `truncate:missing=95`，同样会在写入任何内容之前被拒绝，运行以退出码 2 结束。

在违反格式规则的损坏旁边要求 `--expected accept` 也会被拒绝，因为遵守规则的程序都不会接受这样的文件。在结果取决于你的系统的情况下，`accept` 是允许的，并会记录你的规则。如果被测系统应该修复文件，请写 `sanitize`，如果这正是你想弄清的问题，请写 `unspecified`，这两者以及 `reject` 都照常有效。把 `truncate` 放在 `append-junk` 之后会被拒绝，因为它会截掉刚加上的字节，会改变压缩包长度的损坏也会被拒绝，如果这个压缩包的大小由其内容决定。PDF 损坏与 `truncate` 或 `zero-head` 一起列出时，也因为同样的原因被拒绝：两者都可能截掉或覆盖它所破坏的部分。同一种 PDF 损坏列出两次也是如此，因为第二次可能会把第一次破坏的字节恢复原状。

## 📜 配方

配方是描述整次运行的 YAML 文件。把它和测试一起提交，fixture 就不再是仓库里的二进制文件：

```yaml
# fixtures.yaml
version: 1
seed: 7741

defaults:
  label: true

targets:
  - id: invoices
    format: pdf
    count: 25
    size: 300kb
    name: invoice_{index:04}.pdf
    properties:
      pages: 3
      page_size: a4
    expected: accept

  - id: over_the_limit
    format: png
    count: 2
    size: 12mb
    expected:
      outcome: reject
      reason: size_limit

  - id: bundle
    format: zip
    contains:
      - format: txt
        count: 200
        size: 4kb

output:
  dir: ./fixtures
  manifest: manifest.json
```

```
tfg validate fixtures.yaml
tfg generate fixtures.yaml
```

### 顶层键

| 键 | 含义 |
|---|---|
| `version` | 配方格式的版本。`1` |
| `seed` | 让运行可以重现的数字。种子相同，字节就相同 |
| `defaults.label` | 在每个文件中写入说明内容的标签。默认为 `true` |
| `targets` | 要生成的批次列表。见下文 |
| `extends` | 作为基础的预设，例如 `preset:size-boundaries`。它的文件排在前面，你的 `targets` 加在后面。请看[以预设为基础](#以预设为基础) |
| `with` | 预设的参数，写法与命令行选项相同：`limit: 5mb`、`spread: 1B,1kb,1mb`、`format: png`。没有写的参数使用默认值，清单会说明这一点 |
| `output.dir` | 文件和清单写到哪里。相对路径以你运行命令的文件夹为起点，而不是配方所在的文件夹 |
| `output.manifest` | 清单的文件名。默认为 `manifest.json` |

因此，存放在 `recipes/` 中、写有 `dir: out` 的配方，会写入你当前位置的 `out`，而不是配方旁边。如果想固定位置，请使用绝对路径或 `--out`。

### 批次的键

| 键 | 含义 |
|---|---|
| `id` | 批次的名称，它的种子也由此推导 |
| `format` | 下文列出的格式之一 |
| `count` | 多少个文件。默认为 `1` |
| `size` | 每个文件的精确大小，对于设置了 `width` 和 `height` 的图片也可以写 `smallest` |
| `size-range` | 每个文件从一个范围中取大小，例如 `1kb-8kb` |
| `boundary` | 围绕一个限制的三个文件：低于、等于、高于 |
| `contains` | 用于压缩包：由 `format`、`count` 和 `size` 组成的条目 |
| `name` | 名称模板，例如 `invoice_{index:04}.pdf` |
| `send-as` | 把这些文件交给你的系统时使用的名称，用于任何磁盘都无法保存的名称，例如 `../climbed_out.jpg` |
| `label` | 为这个批次覆盖 `defaults.label` |
| `damage` | 故意损坏文件，是一个按顺序执行的列表。请看 [`tfg damage`](#tfg-damage) |
| `group` | 写入清单的标记，用于在报告中分组 |
| `purpose` | 用你自己的话说明这些文件的用途。它会写入清单以及旁边的说明文件 |
| `properties` | 该格式自己的设置。见下面的表格 |
| `expected` | 你的系统应该如何处理这些文件 |

**每个批次必须且只能有 `size`、`size-range`、`boundary` 和 `contains` 中的一个**。写了两个是错误，一个都没有也是错误。

### 声明预期

简短写法，只需要结果时使用：

```yaml
expected: accept
```

完整写法，原因也重要时使用：

```yaml
expected:
  outcome: reject
  reason: size_limit
```

**结果**：`accept`、`reject`、`sanitize`、`unspecified`。

**原因**是一个固定的列表，这样报告就可以按原因分组：

`content_malformed`、`count_limit`、`dimensions_limit`、`duplicate`、`encoding_invalid`、`extension_rule`、`filename_invalid`、`filename_too_long`、`filename_traversal`、`malware_signature`、`mime_mismatch`、`nesting_depth`、`none`、`size_limit`、`size_zero`.

原因指的是**所涉及的规则**，而不是判定结果。所以同一个原因可以搭配任何一种结果：比限制少一个字节的文件是 `accept`，但它涉及的规则仍然是 `size_limit`。

### 以预设为基础

配方可以从预设的一组文件开始，再加上自己的文件：

```yaml
version: 1
seed: 7
extends: preset:size-boundaries
with:
  limit: 5mb
  format: png
targets:
  - id: our-legacy-format
    format: tiff
    count: 1
    size: 3mb
```

这与运行 `tfg preset eject size-boundaries --limit 5mb --format png` 并在下面加上那个额外的批次完全相同，逐字节一致。文件更短，写明了这组文件回答的问题，清单会在 `run.preset` 中记录预设，并把你没有写的参数列为 `defaulted`。如果批次的 `id` 已被预设使用，运行会被拒绝，绝不会悄悄替换。只有 `extends` 而没有自己的 `targets` 的配方是有效的，把预设的运行提交到仓库就是这样做的。`--limit` 和其他预设选项不能与配方文件一起使用，它们应该写在配方的 `with` 中。

### 尚未支持

这些键能被识别，但会**被拒绝并给出说明**，绝不会悄悄忽略：`policy`、`engine`、`defaults.fill`、批次中的 `fill`、`output.split_threshold`。`extends` 目前只能指定预设，所以一个配方还不能以另一个文件为基础。

## 📁 格式详解

格式列表在本文件的开头部分。每种格式都以精确的大小生成，并在发布前用独立的读取程序检查：PNG 会被打开并比较像素，DOCX 由三个不同的库读回，压缩包会被解压。

```
tfg formats           # every format, with fidelity, determinism and smallest size
tfg formats png       # what a single format accepts
```

### 各格式的设置

在命令行中用 `--set key=value` 设置，或在配方中写在 `properties:` 下。`tfg formats <id>` 会输出每项设置允许的范围或取值列表：

| 格式 | 设置 |
|---|---|
| `pdf` | `pages`、`page_size`、`orientation`、`rotate`、`pdf_version`、`compression`，页面内容 `content`、`blank_pages` 和 `images`，表单和链接 `form_fields`、`bookmarks`、`links`，附件 `attachments`、`attachment_format`、`attachment_size`，加锁 `encryption`、`password`、`owner_password`、`permissions`，以及文档属性 `title`、`author`、`subject`、`keywords`、`creator`、`producer`、`created`、`modified` |
| `png` | `width`、`height`、`content`、`text`、`background`、`foreground`、`guides` |
| `bmp`、`tiff`、`webp` | `width`、`height` |
| `gif` | `width`、`height`、`frames` |
| `jpg` | `width`、`height`、`quality`、`content`、`text`、`background`、`foreground`、`guides` |
| `avif`、`jxl` | `width`、`height`、`quality` |
| `ico` | `width`、`height`、`embed` |
| `wav` | `sample_rate`、`bit_depth`、`channels`、`content` |
| `webm`、`mp4` | `width`、`height`、`duration`、`change_interval`、`frame_rate`、`keyframe_interval`、`quality` |
| `zip` | `entries`、`entry_format`、`entry_size`、`compression`、`depth`、`directory_entries`、`password`、`encryption` |
| `targz` | `entries`、`entry_format`、`entry_size`、`compression`、`depth`、`directory_entries`、`entry_mode`、`entry_owner` |
| `docx` | `paragraphs` |
| `xlsx` | `rows`、`columns` |
| `pptx` | `slides` |
| `rtf` | `characters`、`text_encoding`、`elements`、`nesting`、`links`、`inline`、`inline_format`、`inline_size`、`picture_data` |
| `csv` | `delimiter`、`line_ending`、`header`、`quote_style`、`columns` |
| `log` | `entry_format`、`timestamps`、`rate`、`methods`、`status_mix`、`level_mix`、`ip_version`、`line_ending` |
| `txt`、`md`、`xml` | `encoding`、`bom` |
| `json` | `formatting` |
| `geojson` | `geometry`、`formatting`、`precision`、`altitude`、`vertices`、`holes`、`winding`、`antimeridian`、`unlocated`、`ids`、`bbox` |
| `multipart` | `files`、`file_format`、`file_size`、`field`、`filename_style`、`part_type`、`line_endings` |
| `json-base64` | `file_encoding`、`file_format`、`field`、`name_field`、`type_field` |
| `otlp` | `signal`、`formatting`、`batch`、`start`、`rate`、`depth`、`status_mix`、`level_mix`、`trace_context`、`metric_kind`、`temporality`、`exemplars`、`interval`、`id_encoding`、`enum_encoding`、`key_case`、`large_numbers`、`bom`、`time_order`、`end_before_start`、`empty_envelope`、`body`、`non_finite` |
| `eml` | `body`、`layout`、`text_encoding`、`charset`、`headers`、`recipients`、`line_endings`、`attachments`、`attachment_format`、`attachment_size`、`filename_style`、`message_depth`、`inline`、`inline_format`、`inline_size` |
| `svg` | `width`、`height`、`content`、`text`、`background`、`foreground`、`guides` |
| `html` | `structure`、`nesting`、`characters`、`elements`、`links`、`bom`、`formatting`、`styles`、`inline`、`inline_format`、`inline_size` |
| `ini` | `assignment`、`comments`、`letters`、`line_ending`、`encoding`、`bom`、`pitfall` |
| `env` | `quote_style`、`export`、`letters`、`line_ending`、`bom`、`pitfall` |
| `ics` | `component`、`times`、`recurrence`、`attendees`、`alarm`、`letters`、`line_ending`、`pitfall` |
| `vcf` | `version`、`phones`、`photo`、`letters`、`line_ending`、`pitfall` |
| `srt` | `cue_lines`、`tags`、`letters`、`line_ending`、`encoding`、`bom`、`pitfall` |
| `fastq` | `read_length`、`layout`、`quality_scores`、`read_names`、`trimmed`、`unknown_bases`、`line_ending`、`pitfall` |
| `mt940` | `details`、`envelope`、`currency`、`statement_entries`、`line_ending`、`code_page`、`pitfall` |
| `elixir0` | `orders`、`payment_date`、`line_ending`、`code_page`、`pitfall` |
| `nacha` | `sec_code`、`direction`、`addenda`、`batch_entries`、`payment_date`、`line_ending`、`pitfall` |
| `parquet` | `compression`、`group_rows`、`nulls`、`timestamp_type`、`dictionary`、`letters`、`pitfall` |
| `ps1` | `interaction`、`exit_code`、`run_seconds`、`streams`、`requires`、`letters`、`line_ending`、`encoding`、`bom`、`pitfall` |
| `dicom` | `modality`、`transfer_syntax`、`width`、`height`、`frames`、`study`、`patient`、`letters`、`pitfall` |
| `yaml`、`toml` | 此版本中没有设置，文档的结构是固定的，唯一能指定的是大小 |

```
tfg generate --format jpg --size 500kb --set width=1920 --set height=1080 --set quality=85 --out ./photos
```

**如果要求的大小是格式无法达到的，你会得到一个错误，而不会得到大小不对的文件**。错误信息会指出是哪种格式、最小能到多小、为什么有这个下限，以及可以怎么做。`tfg formats` 列出所有下限。

**加了密码的压缩包或 PDF 是 fixture，不是保护手段**。`password` 和 `encryption` 会生成真实的读取程序可以用密码打开的文件，这正是它适合用来测试读取程序的原因。它不提供保密性：加锁所用的数据由运行的种子和密码计算得出，这样同一份配方在每台机器上都会得到相同的文件，而且密码会写入文件旁边的清单，方便测试打开文件。

## 🧾 清单

每次运行结束时，清单会写在文件旁边，运行中断时也不例外。每个文件对应一个条目：

```json
{
  "manifest_version": "1.0",
  "tool": { "name": "testing-files-generator", "version": "1.0.0" },
  "run": {
    "id": "run_b359aa8d94",
    "seed": 0,
    "command": "tfg generate --format png --size 2mb --out ./out",
    "platform": { "os": "windows", "arch": "amd64" },
    "complete": true
  },
  "summary": {
    "file_count": 1,
    "total_bytes": 2097152,
    "by_format": { "png": 1 },
    "by_expected": { "unspecified": 1 }
  },
  "files": [
    {
      "path": "files_0001.png",
      "bytes": 2097152,
      "format": "png",
      "fidelity": "full",
      "determinism": "byte",
      "seed": "8dc2d18c",
      "hashes": { "sha256": "1a1f7c..." },
      "properties": { "width": 640, "height": 480 },
      "expected": {
        "outcome": "unspecified",
        "detail": "No expectation was declared for this file.",
        "confidence": "policy_dependent"
      }
    }
  ]
}
```

运行来自配方时会加上 `recipe_hash`，来自预设时会加上 `preset` 和 `overrides`，因此总能从清单追溯到生成它的来源。

每个条目还带有 `target_id`，也就是配方中生成该文件的批次的 id，`summary.by_target` 则统计每个批次有多少个文件。这样，包含多个批次的配方就可以按批次检查，而不必查看文件名。

如果某个文件要测试的是任何磁盘都无法保存的名称，例如 `../climbed_out.jpg`，它会以普通名称写入，而那个名称放在条目的 `send_as` 中。上传文件时请使用该名称。`tfg` 从不把它当作路径：`verify` 和 `cleanup` 只看 `path`。

## 🖥️ 桌面窗口

同一个引擎加上窗口，适合不写脚本的测试。它不是精简版：有一项测试会逐项比较两种界面的功能，任何只有其中一方能做到的事都必须声明并说明理由，而不会悄悄地越差越远。

共有六个界面：单个批次、预设、多个批次、工具、首选项和关于。它会在写入任何内容之前显示一次运行要占用多少空间，运行时报告进度，也可以中途取消，而不会留下只写了一半的文件。“首选项”说明窗口在两次运行之间保留什么，并提供 [AI 助手](#-ai-助手-mcp)的开关。

窗口支持 19 种语言：巴西葡萄牙语、波兰语、德语、俄语、法语、韩语、荷兰语、简体中文、捷克语、罗马尼亚语、日语、土耳其语、乌克兰语、西班牙语、意大利语、印度尼西亚语、英语、越南语和繁体中文。如果你系统的语言在其中，窗口就用该语言打开，否则使用英语。可以在“首选项”中选择其他语言。只有窗口会切换语言，文件、配方、清单和命令行都不会。日语、韩语和中文使用你系统中的字体绘制，所以没有这类字体的系统会显示问号而不是文字。

把文件夹拖放到窗口上，它就成为输出文件夹。在“工具”界面，拖放的文件或文件夹会填入所选工具的输入框，和点击“选择...”挑选一样。请一次只拖放一个。输入框不能接受的内容会被拒绝，并在输入框下方说明原因，输入框保留原来的内容。

你可以反复在同一个输出文件夹中生成。如果文件夹里已有先前的运行，新的运行会放在它旁边：本次运行的每个名称，包括清单的名称，都会加上编号，例如 `files-2_0001.pdf` 和 `manifest-2.json`，已有的内容不会改变。对应的开关“添加到以前的运行旁边”在输出文件夹下方，除非你关闭它，否则一直开启。关闭之后，这样的运行会被拒绝，与命令行中不加 `--number-if-taken` 时相同。

在“单个批次”、“预设”、“多个批次”和“工具”界面，“复制命令”会把与该界面效果相同的 `tfg` 命令放到剪贴板，这样你在窗口中找到的一组设置就可以用到脚本或流水线中。在“多个批次”界面，它会复制两条命令：一条把该界面的配方保存为 `tfg-recipe-<12 characters>.yaml`，放在终端当前所在的文件夹，另一条对该文件运行 `tfg generate`。名称由配方本身决定，所以再次粘贴同样的命令会写出同一个文件。命令在 Windows 上适用于 PowerShell，在 macOS 和 Linux 上适用于 bash 或 zsh。如果终端能通过名称找到 `tfg`，命令就以它开头，如果 `tfg` 在窗口程序旁边，则以它的完整路径开头，两者都找不到时窗口会说明。含有双引号的值需要 PowerShell 7.3 或更新版本，而不是 Windows PowerShell 5.1，窗口也会说明这一点。窗口会拒绝的设置在这里同样会被拒绝，并在对应的输入框下方提示，不会复制任何内容。

“多个批次”界面的“打开配方”会把配方文件读入表单，这样你就可以查看、修改并运行一组文件。如果该界面无法打开某个文件，它会说明原因并拒绝，表单保持原样。

<p>
  <img src="web/public/assets/window/single-batch.png" width="49%" alt="窗口的“单个批次”界面：格式、大小、文件数量、损坏方式以及写入位置">
  <img src="web/public/assets/window/presets.png" width="49%" alt="窗口的“预设”界面，显示所选预设回答的问题以及它通常能发现什么">
</p>
<p>
  <img src="web/public/assets/window/several-batches.png" width="49%" alt="窗口的“多个批次”界面，每个批次都有自己的格式、大小和损坏方式，顶部是“打开配方”按钮">
  <img src="web/public/assets/window/tools.png" width="49%" alt="窗口的“工具”界面，文件的校验和与用来比较的校验和一致">
</p>

## 🤖 AI 助手 (MCP)

`tfg mcp` 是一个本地 MCP 服务器。把它接到 Claude、Copilot、Codex、Gemini CLI 或其他助手应用，然后说出你的测试需要哪些文件，例如“五张 300 KB 的 PDF 发票，再来一张刚好超过我们 10 MB 限制的 PNG”。助手会先给你看计划，然后生成文件和清单，或者给你一份由你自己运行的配方。

在你允许之前，什么都不会工作。新建一个放测试文件的文件夹，把它开放给助手，再加上适合你的应用的文本：

```
mkdir test-files
tfg mcp allow act --folder ./test-files
tfg mcp config claude-code
```

| 命令 | 作用 |
|---|---|
| `tfg mcp allow read [--folder <dir>]` | 允许助手询问可以生成什么、制定计划，并读取文件夹中的文件 |
| `tfg mcp allow act [--folder <dir>]` | 还允许助手在文件夹中生成文件 |
| `tfg mcp config <app>` | 输出把服务器加入应用所需的文本，并说明放在哪里。不写应用名称时，列出它认识的应用 |
| `tfg mcp status [--json]` | 说明目前允许什么 |
| `tfg mcp deny [act] [--folder <dir>]` | 收回权限：全部收回、只收回生成文件的权限，或收回某个文件夹 |
| `tfg mcp` | 服务器本身，由应用启动 |

窗口的“首选项”中，“AI 助手”部分有同样的开关。

- **它留在你的电脑上**。应用在本机启动 `tfg` 并直接与它通信。不打开端口，也不建立任何连接。
- **它只在你开放的文件夹中工作**。指向文件夹之外的路径或链接会被拒绝，开放你的主文件夹或整个磁盘也会被拒绝。
- **它从不覆盖文件**，只能删除它自己在同一个会话中生成的文件，而且要先显示列表。
- **助手读到的内容会发送给运营它的公司**。文件名、计划和清单会成为你对话的一部分，所以请开放装测试文件的文件夹，而不是装有客户数据的文件夹。

[网站上的 AI 助手页面](https://testingfilesgenerator.donislawdev.com/docs/mcp/)（英文）列出服务器的每个工具和每个应用的设置方法。

## ⚙️ 在 CI 中使用

它就是为此设计的。每种结束方式都有自己的退出码，供机器读取的输出写到标准输出，失败的运行不会在那里输出任何内容：

| 退出码 | 含义 |
|---|---|
| `0` | 一切正常 |
| `1` | 工具内部发生意外错误 |
| `2` | 命令或选项有误 |
| `3` | 配方无效 |
| `4` | 该格式无法满足要求 |
| `5` | 读取或写入失败 |
| `6` | 磁盘空间不足 |
| `7` | `verify` 发现不一致，或者工具找到了它要找的问题：校验和不同、压缩包解压不安全、响应与清单的预期不符 |
| `8` | 运行已结束，但没有生成全部内容 |
| `130` / `143` | 被 Ctrl+C 中断，或被信号停止 |

```yaml
- name: build the fixtures
  run: tfg generate fixtures.yaml --out ./fixtures

- name: run the tests
  run: pytest tests/

- name: nothing moved
  run: tfg verify ./fixtures/manifest.json
```

无效的配方**不会写出任何文件**，并会一次报告所有问题，每个问题都指明是哪项设置。用 Ctrl+C 停止的运行仍然会留下清单，而且绝不会留下只写了一半的文件。

### 在 GitHub Actions 中

在 Linux 运行器上，Docker 镜像不需要安装步骤：

```yaml
- name: build the fixtures
  run: docker run --rm --network none --user "$(id -u):$(id -g)" -v "$PWD:/work" ghcr.io/donislawdev/tfg:1.0.0 generate fixtures.yaml --out fixtures
```

请写明版本，而不是 `latest`，这样同一份配方到下个月仍会得到相同的字节。

Windows 和 macOS 运行器无法运行这个镜像。在那里，请下载适合该运行器的压缩包，检查后加入 PATH。之后的每个步骤，无论用哪种 shell，都可以使用 `tfg`。校验和说明压缩包完整无缺，attestation 则说明它由本项目的发布工作流生成。这份 attestation 针对的是签名之后实际发布的文件，所以命令中写明了 SPDX 谓词。在 macOS 上需要 Apple 芯片的运行器，例如 `macos-latest`，因为 Mac 版只有这一种构建。

```yaml
- name: install tfg
  shell: bash
  env:
    GH_TOKEN: ${{ github.token }}
  run: |
    version=1.0.0
    arch=amd64
    if [ "$RUNNER_ARCH" = ARM64 ]; then arch=arm64; fi
    case "$RUNNER_OS" in
      Windows) archive="tfg_${version}_windows_${arch}.zip" ;;
      macOS) archive="tfg_${version}_macos_arm64.tar.gz" ;;
      *) archive="tfg_${version}_linux_${arch}.tar.gz" ;;
    esac
    cd "$RUNNER_TEMP"
    url="https://github.com/donislawdev/TestingFilesGenerator/releases/download/v$version"
    curl -fsSLO "$url/$archive"
    curl -fsSLO "$url/verify-SHA256SUMS.txt"
    grep " $archive\$" verify-SHA256SUMS.txt | shasum -a 256 -c
    gh attestation verify "$archive" --repo donislawdev/TestingFilesGenerator \
      --predicate-type https://spdx.dev/Document/v2.3
    mkdir tfg
    if [ "${archive##*.}" = zip ]; then unzip -q "$archive" -d tfg; else tar -xzf "$archive" -C tfg; fi
    echo "$RUNNER_TEMP/tfg" >> "$GITHUB_PATH"
```

### PowerShell 脚本还需要多写一行

PowerShell 不会把程序的退出码传到 `.ps1` 文件之外。用 `-File` 运行脚本时，即使里面的工具拒绝执行，脚本也会返回 `0`，于是本该变红的构建却变绿了：

```powershell
tfg generate fixtures.yaml --out ./fixtures
exit $LASTEXITCODE
```

加上最后这一行就够了。这是 PowerShell 的行为，与本工具无关，无论哪种情况，工具返回的都是上面表格中的退出码。`cmd`、`bash` 和 `zsh` 不需要额外的写法。

## ❓ 常见问题

### 这与 `dd`、`fsutil` 或 `truncate` 有何不同？

它们给你的是大小正确但内容空空如也的文件。用这种方式做出的名为 `photo.png` 的 2 MB 文件并不是 PNG，所以任何真正解析它的程序都会因为错误的原因拒绝它，而你的测试也会因为错误的原因通过。在这里，它是大小正好 2 MB 的真实 PNG，可以在图片查看器中打开，并附带一份说明，写明你的系统应该如何处理它。

### 它免费吗？我能在工作中使用吗？

免费，也可以在工作中使用。它采用 GPL-3.0，不收取任何费用。

### 我能在闭源产品中使用生成的文件吗？

可以。许可证涵盖的是工具的代码，而不是工具生成的内容。生成的文件、配方和清单属于输出而非衍生作品，所以你可以提交它们并随产品分发，不负任何义务。

### 文件包含真实的个人数据吗？

不包含。里面的一切都由种子合成。不读取任何数据集，不联系任何服务，也不嵌入任何第三方内容。

### 在另一台机器上能得到相同的文件吗？

能，只要配方和种子相同，就能逐字节一致。项目在每次改动时都会测试这一点，要打破它必须提升主版本号。

### 它需要联网吗？

从不需要。没有遥测，没有更新检查，没有云客户端，命令行二进制文件里甚至没有编译进网络栈。

窗口有两个链接，“捐赠”和“GitHub”，点击其中一个会把地址交给你的浏览器。连接由你的浏览器建立，而且只在你要求时才会发生。程序自己从不建立连接。

如果你把 AI 助手接到它上面，该助手的应用通常要通过互联网工作，`tfg mcp` 的回答也会进入你的对话。在你允许之前，这项功能是关闭的。

### 为什么在 Windows 上处理数千个文件更慢？

因为 Windows 查看每个路径的开销更大，而遍历数千个文件的命令要查看数千个路径。

在同一台机器上用 3000 个 1 kB 的文件实测：`verify` 在 Windows 上约需 0.9 秒，在容器中的 Linux 上约需 0.2 秒。输出文件夹所在的层级会改变 Windows 的数字：同样的 3000 个文件，如果放在 `C:\fixtures` 这样的短路径下，检查时间大约减半，因为文件上方的每一级文件夹都属于被查看的内容。

如果杀毒软件在监视你生成文件的文件夹，把该文件夹排除在外也有帮助。本工具写出的文件由种子虚构而来，里面没有任何可供查杀的内容。

### 如果我要求的东西不可能做到呢？

你会得到一个说明原因并附带建议的错误，不会得到文件。默不作声和悄悄取整，是本工具绝不会做的两件事。

### 我能生成故意损坏的文件吗？

可以。加上 `--damage zero-head`，文件的大小仍然正好是你要的，开头的字节则被零覆盖。大多数读取程序会拒绝它，对大多数格式，清单也会说明你的系统应该拒绝它。`--damage truncate` 会截掉末尾，`--damage append-junk` 会在末尾之后写入字节，大小同样正好是你要的，清单还会说明截断落在哪里。另外五种会破坏 PDF 的某一个部分。[`tfg damage`](#tfg-damage) 列出了此版本支持的损坏方式、每种方式接受的设置，以及哪些结果取决于你的系统。

```
tfg generate --format png --size 2mb --damage zero-head --out ./zero-head
```

### 接下来会支持哪些格式？

`7z` 和 `mp3`。

## 🚧 目前的进展

如实说明范围，因为夸大其词的工具只会浪费你一个下午。

**可以完整使用**：上面的每种格式、预设、损坏方式和工具，配方，桌面窗口，`generate`、`validate`、`verify`、`cleanup`，围绕限制的文件组，压缩包内容，大小范围，各格式的设置，清单，以及上面的每个退出码。

**还没有的**：`7z` 和 `mp3` 格式，以及[尚未支持](#尚未支持)中列出的配方键。Linux 的下载包没有签名。

发现了问题，或者想要某种格式？[问题跟踪器](https://github.com/donislawdev/TestingFilesGenerator/issues)是开放的，关于接下来做什么的讨论也是。

想帮忙？[CONTRIBUTING.md](CONTRIBUTING.md)（英文）说明了一项改动要满足什么条件才能合并，以及如何在不写任何 Go 代码的情况下把窗口翻译成另一种语言。

## 🔒 生成的文件里一切都是虚构的

内容由种子合成。姓名、地址、电子邮件地址、IP 地址、时间戳、发票号码、日志行以及其他所有值都由算法产生，不描述任何人。其中不代表任何真实的个人、公司、账户或系统，如有雷同，纯属巧合。

也没有任何内容是从别处复制来的。工具不读取任何数据集，不联系任何服务，也不嵌入任何第三方内容，它使用的词汇来自为本项目编写的一份简短的普通英语单词表。这也是输出可以放心提交的原因：在这里生成的 fixture 不含个人数据，所以不会让你的仓库受到隐私法规的约束。

有两点是它不能保证的。生成的值可能碰巧与真实的值相同，任何随机字符串都是如此，所以请把生成的电子邮件地址视为不可用，而不是未被使用，不要向它发送任何东西。另外，这些文件是用来考验软件的，不是为了让读者信以为真，所以当你需要真实的数据分布时，它们不能代替经过匿名处理的生产数据。

## 📄 许可证

Copyright (C) 2026 DonislawDev。本项目采用 AI 辅助的工作流程开发。

以 GNU 通用公共许可证第 3 版发布。全文见 [LICENSE](LICENSE)。运行 `tfg license` 可以查看简短版本，其中说明了它对你生成的文件意味着什么。

二进制文件中编译了其他项目的代码。它们的许可证和版权声明见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。

**你生成的文件归你所有**。使用本工具不会让你的项目受 GPL 约束。

---

如果它为你省下一个下午，点一颗星能帮助其他测试人员找到它，你也可以[支持本项目](https://donislawdev.com/support/)。
