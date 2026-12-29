# Third party notices

Testing Files Generator is Copyright (C) 2026 DonislawDev and is licensed under
the GNU General Public License, version 3. See [LICENSE](LICENSE).

A compiled binary also contains code from the projects below. Their licences
require that their copyright notices travel with any copy, including a binary
one, so this file is part of every release. Each is compatible with GPL-3.0.

If you build from source you are not distributing their code and this file is
informational. If you hand somebody a built binary, hand them this file too.

## Which binary contains what

There are two, and they do not carry the same code. Most people run only the
first, so the difference is worth stating rather than leaving to be assumed.

| binary | what it is | third party code in it |
|---|---|---|
| `tfg` | the command line | the Go runtime, and **four** modules: `github.com/goccy/go-yaml`, `github.com/gen2brain/gav1d`, `github.com/gen2brain/jxl` and `golang.org/x/text` - plus `golang.org/x/image` for one bitmap font, and `golang.org/x/sys` on Linux and macOS, whose notices are in the window's table below |
| `tfg-gui` | the desktop window | the same, plus **15** more for the library it is drawn with |

The window is a separate binary because the command line uses none of what draws
it. A server or a build agent running `tfg` therefore carries none of the 17
modules in the window's table but two - `golang.org/x/image`,
for the bitmap font a scanned PDF page draws its words in, and
`golang.org/x/sys`, on Linux and macOS only, for the one system call that gives
a finished file its name without replacing anything already there. What the command line binary
links is checked rather than asserted: a guard in the source compares it with
the reviewed list of modules, and another refuses a network package in it.

---

## Go standard library and runtime

Copyright 2009 The Go Authors.

Licensed under the BSD 3-Clause "New" or "Revised" License. Every Go program
links the runtime and parts of the standard library, so this notice applies to
`tfg` on every platform. The full text ships with any Go distribution, in the
`LICENSE` file at the root of `GOROOT`, and is the same text reproduced under
`golang.org/x/text` below.

Source: <https://go.googlesource.com/go>

---

## github.com/goccy/go-yaml

Version 1.19.2. Reads the recipe file.

```
MIT License

Copyright (c) 2019 Masaaki Goshima

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

Source: <https://github.com/goccy/go-yaml>

---

## golang.org/x/text

Version 0.45.0. Supplies Unicode normalisation, used to decide whether two file
names are one name spelled two ways.

```
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

`golang.org/x/text` also ships a `PATENTS` file granting a patent licence on
the same terms as the Go project. Its text is at
<https://go.googlesource.com/text/+/refs/heads/master/PATENTS>.

Source: <https://go.googlesource.com/text>

---

## github.com/gen2brain/gav1d

Version 0.4.1. Codes and reads AV1, which is what the picture inside an
AVIF is. It is written in Go and assembly with no C in it and no module
of its own behind it, so it brings nothing else along.

```
Copyright (c) 2018-2025, VideoLAN and dav1d authors
Copyright (c) 2016, Alliance for Open Media
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
   list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS BE LIABLE FOR
ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

It also ships a `PATENTS` file carrying the **Alliance for Open Media
Patent License 1.0**, which grants a patent licence for AV1 and withdraws
it from anybody who sues over the codec. The full text is in the module,
at `PATENTS`, and at <https://aomedia.org/license/patent-license/>.

Source: <https://github.com/gen2brain/gav1d>

---

## github.com/gen2brain/jxl

Version 0.2.3. Codes JPEG XL. It is written in Go and assembly with no C in
it and no module of its own behind it, so it brings nothing else along.

```
Copyright (c) the JPEG XL Project Authors.
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
   list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its
   contributors may be used to endorse or promote products derived from
   this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

It also ships a `PATENTS` file carrying a patent grant from Google: a
perpetual, worldwide, non-exclusive, no-charge, royalty-free licence to the
Google patents necessarily infringed by this implementation of JPEG XL,
withdrawn from anybody who sues over it. The full text is in the module, at
`PATENTS`.

Source: <https://github.com/gen2brain/jxl>

---

## The window binary only

These 17 modules are the library the window is drawn with and what it brings
along. They are in `tfg-gui` and, but for the two named above, in no other
binary this project produces.

Their licences were read from the source of each module on 2026-12-28, the day
the window moved to this library. All are permissive and one way compatible with
GPL-3.0: nine MIT, five BSD-3-Clause, two Apache-2.0 and one BSD-2-Clause. None is
GPL-2.0-only or LGPL, which would not have been compatible.

`github.com/wailsapp/wails/v3` is built from our own copy, published as
`github.com/donislawdev/wails/v3` v3.3.0-nightly.20261228.tfg.2. The copy is the
version in the table with three changes and with the parts left out that this
window does not use. It is under the same MIT licence, and `go.mod` says beside
its name what was changed.

`github.com/ebitengine/hideconsole` and `github.com/ebitengine/purego` carry the
unmodified Apache text with the copyright placeholder left as
`{yyyy} {name of copyright owner}`, so there is no copyright line to quote and the
table says so rather than inventing one. Both are published by the Ebitengine
project.

| module | version | licence | copyright |
|---|---|---|---|
| `github.com/wailsapp/wails/v3` | v3.3.0-nightly.20261228 | MIT | (c) 2018-Present Lea Anthony |
| `github.com/charmbracelet/x/ansi` | v0.11.4 | MIT | (c) 2023 Charmbracelet, Inc. |
| `github.com/clipperhouse/displaywidth` | v0.7.0 | MIT | (c) 2025 Matt Sherman |
| `github.com/clipperhouse/stringish` | v0.1.1 | MIT | (c) 2025 Matt Sherman |
| `github.com/clipperhouse/uax29/v2` | v2.4.0 | MIT | (c) 2020 Matt Sherman |
| `github.com/ebitengine/hideconsole` | v1.0.0 | Apache-2.0 | none stated, see below |
| `github.com/ebitengine/purego` | v0.11.3 | Apache-2.0 | none stated, see below |
| `github.com/go-ole/go-ole` | v1.3.0 | MIT | (c) 2013-2017 Yasuhiro Matsumoto |
| `github.com/godbus/dbus/v5` | v5.2.4 | BSD-2-Clause | (c) 2013, Georg Reinke (<guelfey at gmail dot com>), Google |
| `github.com/lucasb-eyer/go-colorful` | v1.3.0 | MIT | (c) 2013 Lucas Beyer |
| `github.com/mattn/go-runewidth` | v0.0.24 | MIT | (c) 2016 Yasuhiro Matsumoto |
| `github.com/nicksnyder/go-i18n/v2` | v2.7.0 | MIT | (c) 2014 Nick Snyder https://github.com/nicksnyder |
| `github.com/srwiley/rasterx` | v0.0.0-20220730225603-2ab79fcdd4ef | BSD-3-Clause | (c) 2018, Steven R Wiley |
| `golang.org/x/image` | v0.49.0 | BSD-3-Clause | 2009 The Go Authors. |
| `golang.org/x/sync` | v0.25.0 | BSD-3-Clause | 2009 The Go Authors. |
| `golang.org/x/sys` | v0.51.0 | BSD-3-Clause | 2009 The Go Authors. |
| `golang.org/x/term` | v0.48.0 | BSD-3-Clause | 2009 The Go Authors. |

### Code copied into the window's library

`github.com/wailsapp/wails/v3` holds code of other projects, each under the
licence it came with. A list of modules cannot name them, so they are named here,
with the folder of the module each one is in.

| what | where in the module | licence | copyright |
|---|---|---|---|
| Ebitengine | `internal/fluidui/gpu/` | Apache-2.0 | 2013 The Ebitengine Authors |
| GLFW | `internal/fluidui/gpu/internal/glfw/` | Zlib | (c) 2002-2006 Marcus Geelnard, (c) 2006-2019 Camilla Loewy |
| go-gl/glfw | `internal/fluidui/gpu/internal/glfw/` | BSD-3-Clause | (c) 2012 The glfw3-go Authors. All rights reserved. |
| go-gl/gl | `internal/fluidui/gpu/internal/graphicsdriver/opengl/gl/` | MIT | (c) 2014 Eric Woroshow |
| oksvg | `internal/fluidui/gpu/text/internal/oksvg/` | BSD-3-Clause | (c) 2018, Steven R Wiley |
| Go sources in Ebitengine | `internal/fluidui/gpu/` | BSD-3-Clause | (c) 2009 The Go Authors. All rights reserved. |
| go-text/typesetting | `internal/fluidui/typesetting/` | Unlicense OR BSD-3-Clause | 2021 The go-text authors |
| HarfBuzz | `internal/fluidui/typesetting/harfbuzz/` | MIT | (c) 2021 B. KUGLER, (c) 2010-2020 Google, Inc., (c) 2018-2020 Ebrahim Byagowi, (c) 2019, 2020 Facebook, Inc., (c) 2012 Mozilla Foundation, (c) 2011 Codethink Limited, (c) 2008, 2010 Nokia Corporation and/or its subsidiary(-ies), (c) 2009 Keith Stribley, (c) 2009 Martin Hosken and SIL International, (c) 2007 Chris Wilson, (c) 2006 Behdad Esfahbod, (c) 2005 David Turner, (c) 2004, 2007-2010 Red Hat, Inc., (c) 1998-2004 David Turner and Werner Lemberg |
| JBIG2 decoder | `internal/fluidui/pdf/jbig2/` | Apache-2.0 | none stated, see below |
| JPEG 2000 decoder | `internal/fluidui/pdf/jpx/` | Apache-2.0 | 2025 go-jpeg2000 Authors |
| Skia | `internal/fluidui/gpudraw/` | BSD-3-Clause | (c) 2011 Google Inc. All rights reserved. |
| go-webview2 | `internal/webview2/` | ISC | (c) 2020 John Chadwick, (c) 2022 Wails Project Developers |
| w32 and winc | `pkg/w32/` | BSD-3-Clause AND MIT | (c) 2010-2012 The w32 Authors, (c) 2019 winc Authors |
| go-common-file-dialog | `internal/go-common-file-dialog/` | MIT | (c) 2019 Harry Phillips |
| Lucide icons | `pkg/fluidui/lucide/` | ISC AND MIT | (c) 2026 Lucide Icons and Contributors, (c) 2013-present Cole Bemis |
| shadcn/ui | `pkg/fluidui/` | MIT | (c) 2023 shadcn |
| Embla Carousel | `pkg/fluidui/` | MIT | (c) David Jerleke. |
| tweakcn themes | `pkg/fluidui/` | Apache-2.0 | none stated |
| Unicode data | `internal/fluidui/typesetting/` | Unicode-3.0 | (c) 1991-2026 Unicode, Inc. |

`go-text/typesetting` may be used under either of its two licences, and the text
that travels with it here is the BSD-3-Clause one. GLFW was written again in Go
from the C library, so what is linked is an altered version and not the original
software. The second of its names is spelled with an o umlaut in the source, and
this file is plain ASCII.

The JBIG2 decoder is derived in part from the gobig2 project, which is under
Apache-2.0, and was changed by the authors of Wails for their reader of PDF
files. The notice in its folder says so, and neither that notice nor the sources
carry a copyright line. The JPEG 2000 decoder is derived in part from
go-jpeg2000, also under Apache-2.0, and was changed by them in the same way.

The licence file of HarfBuzz names these holders:

```
Copyright (c) 2021 B. KUGLER
Copyright (c) 2010,2011,2012,2013,2014,2015,2016,2017,2018,2019,2020  Google, Inc.
Copyright (c) 2018,2019,2020  Ebrahim Byagowi
Copyright (c) 2019,2020  Facebook, Inc.
Copyright (c) 2012  Mozilla Foundation
Copyright (c) 2011  Codethink Limited
Copyright (c) 2008,2010  Nokia Corporation and/or its subsidiary(-ies)
Copyright (c) 2009  Keith Stribley
Copyright (c) 2009  Martin Hosken and SIL International
Copyright (c) 2007  Chris Wilson
Copyright (c) 2006  Behdad Esfahbod
Copyright (c) 2005  David Turner
Copyright (c) 2004,2007,2008,2009,2010  Red Hat, Inc.
Copyright (c) 1998-2004  David Turner and Werner Lemberg
```

The licence texts follow, one copy each. They differ only in the copyright line,
which is in the tables above.

### Apache-2.0

```
Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "[]"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright 2014 Brave New Software Project, Inc.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
```

### BSD-2-Clause

```
Copyright (c) 2013, Georg Reinke (<guelfey at gmail dot com>), Google
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:

1. Redistributions of source code must retain the above copyright notice,
this list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright
notice, this list of conditions and the following disclaimer in the
documentation and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED
TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR
PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF
LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### BSD-3-Clause

```
BSD 3-Clause License

Copyright (C) 2018 Fyne.io developers (see AUTHORS)
All rights reserved.


Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:
    * Redistributions of source code must retain the above copyright
      notice, this list of conditions and the following disclaimer.
    * Redistributions in binary form must reproduce the above copyright
      notice, this list of conditions and the following disclaimer in the
      documentation and/or other materials provided with the distribution.
    * Neither the name of Fyne.io nor the names of its contributors may be
      used to endorse or promote products derived from this software without
      specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER BE LIABLE FOR ANY
DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### ISC

```
Copyright (c) 2012, Jan Schlicht <jan.schlicht@gmail.com>

Permission to use, copy, modify, and/or distribute this software for any purpose
with or without fee is hereby granted, provided that the above copyright notice
and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND
FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS
OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER
TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF
THIS SOFTWARE.
```

### MIT

```
The MIT License (MIT)

Copyright (c) 2013 TOML authors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
```

### Zlib

Applies to GLFW.

```
Copyright (c) 2002-2006 Marcus Geelnard

Copyright (c) 2006-2019 Camilla Loewy

This software is provided 'as-is', without any express or implied
warranty. In no event will the authors be held liable for any damages
arising from the use of this software.

Permission is granted to anyone to use this software for any purpose,
including commercial applications, and to alter it and redistribute it
freely, subject to the following restrictions:

1. The origin of this software must not be misrepresented; you must not
   claim that you wrote the original software. If you use this software
   in a product, an acknowledgment in the product documentation would
   be appreciated but is not required.

2. Altered source versions must be plainly marked as such, and must not
   be misrepresented as being the original software.

3. This notice may not be removed or altered from any source
   distribution.
```

### Unicode-3.0

Applies to the Unicode data.

```
UNICODE LICENSE V3

COPYRIGHT AND PERMISSION NOTICE

Copyright (c) 1991-2026 Unicode, Inc.

NOTICE TO USER: Carefully read the following legal agreement. BY
DOWNLOADING, INSTALLING, COPYING OR OTHERWISE USING DATA FILES, AND/OR
SOFTWARE, YOU UNEQUIVOCALLY ACCEPT, AND AGREE TO BE BOUND BY, ALL OF THE
TERMS AND CONDITIONS OF THIS AGREEMENT. IF YOU DO NOT AGREE, DO NOT
DOWNLOAD, INSTALL, COPY, DISTRIBUTE OR USE THE DATA FILES OR SOFTWARE.

Permission is hereby granted, free of charge, to any person obtaining a
copy of data files and any associated documentation (the "Data Files") or
software and any associated documentation (the "Software") to deal in the
Data Files or Software without restriction, including without limitation
the rights to use, copy, modify, merge, publish, distribute, and/or sell
copies of the Data Files or Software, and to permit persons to whom the
Data Files or Software are furnished to do so, provided that either (a)
this copyright and permission notice appear with all copies of the Data
Files or Software, or (b) this copyright and permission notice appear in
associated Documentation.

THE DATA FILES AND SOFTWARE ARE PROVIDED "AS IS", WITHOUT WARRANTY OF ANY
KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT OF
THIRD PARTY RIGHTS.

IN NO EVENT SHALL THE COPYRIGHT HOLDER OR HOLDERS INCLUDED IN THIS NOTICE
BE LIABLE FOR ANY CLAIM, OR ANY SPECIAL INDIRECT OR CONSEQUENTIAL DAMAGES,
OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS,
WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION,
ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THE DATA
FILES OR SOFTWARE.

Except as contained in this notice, the name of a copyright holder shall
not be used in advertising or otherwise to promote the sale, use or other
dealings in these Data Files or Software without prior written
authorization of the copyright holder.
```

---

## Files the binaries carry that are not code

Fonts, drawings and scripts are compiled into the binaries too. They are not
modules, so a list of modules never mentions them, and their licences ask for
their notices to travel with them. What is listed here was measured by asking the
compiler which files each package embeds, not by reading its source.

| what | comes from | licence | copyright |
|---|---|---|---|
| Inter, the text of the window | `github.com/wailsapp/wails/v3/internal/fluidui/assets` | OFL-1.1 | Copyright 2016 The Inter Project Authors |
| Ioskeley Mono, the text of the window in the theme named Terminal | `github.com/wailsapp/wails/v3/internal/fluidui/assets` | OFL-1.1 | Copyright 2015-2026, Renzhi Li, and Copyright (c) 2025, Ahmed Hatem |
| Manrope, a second face the library brings along | `github.com/wailsapp/wails/v3/internal/fluidui/assets` | OFL-1.1 | Copyright 2019 The Manrope Project Authors |
| FluidUI pictures | `github.com/wailsapp/wails/v3/internal/fluidui/assets` | MIT | (c) 2018-Present Lea Anthony |
| Wails window scripts | `github.com/wailsapp/wails/v3/pkg/application` | MIT | (c) 2018-Present Lea Anthony |
| Wails page runtime | `github.com/wailsapp/wails/v3/internal/assetserver/bundledassets` | MIT | (c) 2018-Present Lea Anthony |
| Wails icons | `github.com/wailsapp/wails/v3/pkg/icons` | MIT | (c) 2018-Present Lea Anthony |
| Wails update page | `github.com/wailsapp/wails/v3/pkg/updater` | MIT | (c) 2018-Present Lea Anthony |
| Ebitengine shaders | `github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/directx` | Apache-2.0 | 2013 The Ebitengine Authors |
| Fyne icon set, 19 icons of the window | `internal/gui/kit` in this project | BSD-3-Clause | (C) 2018 Fyne.io developers (see AUTHORS) |
| Material Design wrench, the mark of the tools | `internal/gui/kit` in this project | Apache-2.0 | none stated |
| GitHub mark, on the button that opens this project there | `internal/gui/kit` in this project | MIT | (c) 2026 GitHub Inc. |
| Inter Bold outlines, the letters of a placeholder picture - 548 characters of the static Inter Bold from the v4.1 release of github.com/rsms/inter, as whole numbers | `internal/format/placeholder/glyphs` in this project | OFL-1.1 | Copyright 2016 The Inter Project Authors |

`tfg`, the command line binary, carries one file of this list: the Inter Bold
outlines. They are a Modified Version in the terms of the Open Font License - a
subset of the font's letters written in another format, each shape point for
point the font's own - so they travel under that licence, reproduced below, with
the font's copyright line.

None of the fonts declares a Reserved Font Name - checked in the licence file of
each - so the identifier above is OFL-1.1 rather than OFL-1.1-RFN. Inter is a
trademark of Rasmus Andersson.

The icons of the window come from `fyne.io/fyne/v2` v2.8.4, whose theme they were
drawn for. That project ships no separate licence for them and says nothing about
where they came from, so they travel under its BSD-3-Clause licence, whose text is
above. The wrench is from github.com/google/material-design-icons, under the
Apache-2.0 text above, which carries no copyright line of its own.

The GitHub mark is `mark-github-16` of github.com/primer/octicons, under the MIT
text above. The licence covers the drawing. The mark is a trademark of GitHub, and
this program shows it only on the button that opens this project's page there.

The scripts, pages and pictures of the Wails project are for windows that show a
web page. This program opens none, and the files are in the binary because the
library holds them.

The Open Font License below is typeset with dashes and quotation marks outside
ASCII, and every file in this repository is ASCII, so those characters and only
those were replaced by their plain equivalents.

### SIL Open Font License 1.1

Applies to Inter, to Ioskeley Mono, to Manrope and to the Inter Bold outlines.

```
------------------------------
SIL OPEN FONT LICENSE Version 1.1 - 26 February 2007
------------------------------

PREAMBLE
The goals of the Open Font License (OFL) are to stimulate worldwide development of collaborative font projects, to support the font creation efforts of academic and linguistic communities, and to provide a free and open framework in which fonts may be shared and improved in partnership with others.

The OFL allows the licensed fonts to be used, studied, modified and redistributed freely as long as they are not sold by themselves. The fonts, including any derivative works, can be bundled, embedded, redistributed and/or sold with any software provided that any reserved names are not used by derivative works. The fonts and derivatives, however, cannot be released under any other type of license. The requirement for fonts to remain under this license does not apply to any document created using the fonts or their derivatives.

DEFINITIONS
"Font Software" refers to the set of files released by the Copyright Holder(s) under this license and clearly marked as such. This may include source files, build scripts and documentation.

"Reserved Font Name" refers to any names specified as such after the copyright statement(s).

"Original Version" refers to the collection of Font Software components as distributed by the Copyright Holder(s).

"Modified Version" refers to any derivative made by adding to, deleting, or substituting-in part or in whole-any of the components of the Original Version, by changing formats or by porting the Font Software to a new environment.

"Author" refers to any designer, engineer, programmer, technical writer or other person who contributed to the Font Software.

PERMISSION & CONDITIONS
Permission is hereby granted, free of charge, to any person obtaining a copy of the Font Software, to use, study, copy, merge, embed, modify, redistribute, and sell modified and unmodified copies of the Font Software, subject to the following conditions:

1) Neither the Font Software nor any of its individual components, in Original or Modified Versions, may be sold by itself.

2) Original or Modified Versions of the Font Software may be bundled, redistributed and/or sold with any software, provided that each copy contains the above copyright notice and this license. These can be included either as stand-alone text files, human-readable headers or in the appropriate machine-readable metadata fields within text or binary files as long as those fields can be easily viewed by the user.

3) No Modified Version of the Font Software may use the Reserved Font Name(s) unless explicit written permission is granted by the corresponding Copyright Holder. This restriction only applies to the primary font name as presented to the users.

4) The name(s) of the Copyright Holder(s) or the Author(s) of the Font Software shall not be used to promote, endorse or advertise any Modified Version, except to acknowledge the contribution(s) of the Copyright Holder(s) and the Author(s) or with their explicit written permission.

5) The Font Software, modified or unmodified, in part or in whole, must be distributed entirely under this license, and must not be distributed under any other license. The requirement for fonts to remain under this license does not apply to any document created using the Font Software.

TERMINATION
This license becomes null and void if any of the above conditions are not met.

DISCLAIMER
THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL THE COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM OTHER DEALINGS IN THE FONT SOFTWARE.
```

---

## Shipped beside the window binary on Windows

One thing ships NEXT to `tfg-gui.exe` rather than inside it, since 2026-09-17,
and only in the Windows archive: a software OpenGL renderer, for a machine
whose graphics driver offers no OpenGL 2.1 - a virtual machine without 3D
acceleration, a remote desktop, a server. The window loads it only after the
graphics toolkit could not open a window, or when started with
`--software-gl`, and says so on its About screen while it draws with it. On
a machine with a driver it is never loaded. Linux and macOS archives carry
nothing of the kind - Linux has Mesa in the system, and macOS has never
offered the toolkit less than it needs.

| what | files in the archive | licence | copyright |
|---|---|---|---|
| Mesa 3D, llvmpipe software renderer, 26.3.1 | `opengl/libgallium_wgl.dll` and `opengl/opengl32.dll` | MIT AND Apache-2.0 WITH LLVM-exception AND BSL-1.0 | Copyright (C) 1999-2007 Brian Paul, Copyright (C) 2008 VMware, Inc. |

The two files are taken from `x64/` of `mesa3d-26.3.1-release-msvc.7z`, the
MSVC release archive of the pal1000/mesa-dist-win project, version 26.3.1,
whose SHA-256 is
`64e84cf13d67dd354640bf443ed0445e6a83afd06a5729f0750b3744d633b3f1`. The
release workflow downloads that archive, checks the sum before it unpacks
anything, and puts exactly these two files into the Windows archive of the
window:

| file | bytes | SHA-256 |
|---|---|---|
| `opengl/libgallium_wgl.dll` | 61728256 | `8f6a0670aaf73604ea0ad8241af583a4ebc21d8a0c112102fafe2bf7695ef6c4` |
| `opengl/opengl32.dll` | 139264 | `2ae2472a335b400bbc0d16b99981feacb3a7653eb4add6f694ac0e6d6351bbb3` |

The archive carries no licence file of its own - checked on 2026-09-17 and
again for 26.3.1 on 2026-12-07, it holds one readme pointing at a web page
and two deployment scripts - so what is compiled into the two
files was read from the sources of the pinned versions, and the bytes of the
renderer were asked which of the build's components they hold:

- **Mesa 26.3.1** is MIT: the core, the llvmpipe driver and the WGL frontend.
  The core's line is quoted in the table, the driver is Copyright 2007
  VMware, Inc. Read from `docs/license.rst` and `licenses/` of Mesa at the
  `mesa-26.3.1` tag. Three things in that tree carry a GPL identifier and
  none is in these files: Linux kernel headers under `include/drm-uapi`, the
  hardware tables of the etnaviv driver, and files of the freedreno and svga
  drivers, none of which a Windows build compiles.
- **LLVM 23.1.6**, compiled in for llvmpipe's code generation, is Apache-2.0
  WITH LLVM-exception. Its licence file states no copyright line under that
  licence, and the one it does carry - Copyright (c) 2003-2019 University of
  Illinois at Urbana-Champaign - belongs to the legacy licence the same file
  reproduces. Read from `llvm/LICENSE.TXT` at `llvmorg-23.1.6`.
- The **C11 threads shim** Mesa compiles on Windows, `src/c11/impl/threads_win32.c`,
  is BSL-1.0, Copyright yohhoy 2012.
- The **Direct3D 12 headers**, 1.620.2, used by the d3d12 driver that the same
  file also carries, are MIT, Copyright (c) Microsoft Corporation.
- **pal1000/mesa-dist-win**, whose scripts build and publish the archive, is
  MIT, Copyright (c) 2017-2020 pal1000. None of its own code is in the files.
- Neither zlib nor zstd is compiled in, although both stand in the build
  environment: the renderer holds none of their code, and every mention of
  either is LLVM's own text about compression it was built without.

The MIT and Apache-2.0 texts are reproduced above. The two texts below are
reproduced from the files named beside them.

### LLVM-exception

From `llvm/LICENSE.TXT` at `llvmorg-23.1.6`, the exceptions that follow the
Apache License, Version 2.0 there.

```
---- LLVM Exceptions to the Apache 2.0 License ----

As an exception, if, as a result of your compiling your source code, portions
of this Software are embedded into an Object form of such source code, you
may redistribute such embedded portions in such Object form without complying
with the conditions of Sections 4(a), 4(b) and 4(d) of the License.

In addition, if you combine or link compiled forms of this Software with
software that is licensed under the GPLv2 ("Combined Software") and if a
court of competent jurisdiction determines that the patent provision (Section
3), the indemnity provision (Section 9) or other Section of the License
conflicts with the conditions of the GPLv2, you may retroactively and
prospectively choose to deem waived or otherwise exclude such Section(s) of
the License, but only in their entirety and only with respect to the Combined
Software.
```

### BSL-1.0

From `licenses/BSL-1.0` of Mesa at the `mesa-26.3.1` tag.

```
Boost Software License - Version 1.0 - August 17th, 2003

Permission is hereby granted, free of charge, to any person or organization obtaining a copy of the software and accompanying documentation covered by this license (the "Software") to use, reproduce, display, distribute, execute, and transmit the Software, and to prepare derivative works of the Software, and to permit third-parties to whom the Software is furnished to do so, all subject to the following:

The copyright notices in the Software and this entire statement, including the above license grant, this restriction and the following disclaimer, must be included in all copies of the Software, in whole or in part, and all derivative works of the Software, unless such copies or derivative works are solely in the form of machine-executable object code generated by a source language processor.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE, TITLE AND NON-INFRINGEMENT. IN NO EVENT SHALL THE COPYRIGHT HOLDERS OR ANYONE DISTRIBUTING THE SOFTWARE BE LIABLE FOR ANY DAMAGES OR OTHER LIABILITY, WHETHER IN CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

---

## Modules named in the build graph but not linked

`go list -m all` also names `golang.org/x/mod` and `golang.org/x/tools`, which
`golang.org/x/text` requires for the tooling that generates its Unicode tables,
and the modules of the window's former library, which the tests of the former
window still use. No code from them reaches either binary.

---

## Not used

`tfg`, the command line binary, embeds no font files, images, sound or other
third party assets apart from the Inter Bold outlines listed above. The window
binary does, and they are listed above. The pixel
font that draws the label on a generated image is drawn in this repository, in
`internal/format/imagelabel/font.go`, so that a font licence is not a question
this project has to answer. The filler vocabulary is a short list of ordinary
English words written for this project.
