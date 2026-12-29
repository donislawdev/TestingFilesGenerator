<p align="center">
  <a href="README.md">English</a> | <a href="README.zh-Hans.md">简体中文</a> | <b>Português (Brasil)</b> | <a href="README.es.md">Español</a>
</p>

# Testing Files Generator - crie arquivos de teste reais no tamanho exato que quiser, GUI/CLI + MCP + ferramentas para arquivos
<p align="center">
  <b>Siga-me:</b>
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

**Testing Files Generator** é uma ferramenta para engenheiros de QA e desenvolvedores que precisam
de arquivos reais para testar - um formulário de upload, um parser, qualquer coisa que receba um
arquivo e tenha algo a dizer sobre ele. Você escolhe um dos seus 46 formatos e o tamanho que quer,
e recebe **exatamente isso**: peça um PDF de 10 MB e você recebe um PDF que um leitor abre, com 10
MB até o último byte. Cada execução também deixa um manifesto que diz **o que o seu sistema deve
fazer com cada arquivo**, que é a parte que outros geradores deixam para você. GUI + CLI

⭐ **Se poupou o seu tempo, deixe uma estrela.** É assim que a próxima pessoa que precisar dele
para testar descobre que ele existe.

## ⚡ O que ele faz

- **Um tamanho exato** - peça 10485761 bytes e receba exatamente isso.
- **46 formatos reais** - PDF, DOCX, PNG, ZIP, MP4, DICOM, Parquet e outros, e cada arquivo abre
  no seu próprio programa.
- **Configurações para cada formato** - 293 configurações no total: páginas, pixels, linhas,
  qualidade do JPEG, senhas e formulários de PDF, o conteúdo de um arquivo compactado.
- **Arquivos danificados de propósito** - cortados, sobrescritos, com lixo no final ou com uma
  parte de um PDF danificada.
- **Comece por um preset** - conjuntos prontos para limites de tamanho, formulários de upload,
  nomes de arquivo, codificações de texto, PDFs e importação de tabelas.
- **Ajude seu assistente de IA (MCP)** - Claude, Copilot, Codex e outros criam os arquivos para
  você por um servidor MCP local, assim que você permitir.
- **Teste sua API** - requisições prontas para curl, Postman, Bruno, k6 e JMeter que enviam os
  arquivos e conferem as respostas.
- **Teste em torno de um limite** - um byte abaixo, o próprio limite e um byte acima.
- **Diga o que deve acontecer** - o manifesto de cada execução diz quais arquivos seu sistema deve
  aceitar e quais deve rejeitar.
- **Experimente nomes de arquivo difíceis** - espaços, emojis, outros alfabetos, nomes muito
  longos e nomes que fingem ser outro arquivo.
- **Um conjunto de testes inteiro em uma receita** - versione um pequeno arquivo YAML em vez dos
  arquivos. A mesma receita e o mesmo seed geram os mesmos bytes em qualquer máquina.
- **Encaixa nos testes e na CI** - pytest, Playwright, Vitest, Docker e GitHub Actions, com
  códigos de saída e saída em JSON.
- **Arquivos enormes ou milhares de pequenos** - um log de 20 GB ou 10.000 arquivos de formatos e
  tamanhos diferentes em uma única execução.
- **Reduza fotos** - abaixo do tamanho que você definir, ou o menor possível sem diferença
  visível. Os originais ficam como estão.
- **Verifique arquivos que você já tem** - encontre duplicados, compare checksums e veja se é
  seguro descompactar um arquivo.
- **Janela ou linha de comando** - as duas criam os mesmos arquivos. A janela fala 19 idiomas e
  copia o comando do que você configurou.
- **Confira e limpe depois de uma execução** - `tfg verify` aponta cada arquivo que mudou ou
  sumiu, e `tfg cleanup` remove os arquivos que ele criou e nada mais.
- **Offline e grátis** - sem conta, sem telemetria, código aberto sob a GPL-3.0.

![A janela de desktop do Testing Files Generator com a lista de formatos e as configurações de PDF, depois os presets size-boundaries e filename-handling gravando seus arquivos em uma pasta aberta ao lado, e a lista de ferramentas](.github/tfg-in-work.gif)

![O botão Star no topo desta página, com um cursor clicando nele](.github/star-the-repo.gif)

## 🧭 Índice

Este README também é o manual. A versão curta está acima da linha, e a referência completa, abaixo
dela.

- [O que ele faz](#-o-que-ele-faz)
- [Instalação](#-instalação)
- [Início rápido](#-início-rápido)
- [Formatos que ele gera](#-formatos-que-ele-gera)
- [Presets](#-presets)
- [O problema que ele resolve](#-o-problema-que-ele-resolve)
- [O que o torna diferente](#-o-que-o-torna-diferente)
- [Referência](#referência)
  - [Comandos](#️-comandos)
  - [Receitas](#-receitas)
  - [Os formatos em detalhe](#-os-formatos-em-detalhe)
  - [O manifesto](#-o-manifesto)
  - [A janela de desktop](#️-a-janela-de-desktop)
  - [Assistentes de IA (MCP)](#-assistentes-de-ia-mcp)
  - [Uso em CI](#️-uso-em-ci)
  - [Perguntas](#-perguntas)
  - [Em que pé está](#-em-que-pé-está)
  - [Tudo dentro de um arquivo gerado é inventado](#-tudo-dentro-de-um-arquivo-gerado-é-inventado)
  - [Licença](#-licença)

## 📦 Instalação

**Baixe um binário.** Pegue o arquivo compactado do seu sistema na [página de
versões](https://github.com/donislawdev/TestingFilesGenerator/releases), descompacte-o e execute o
programa. `tfg` é a linha de comando e `tfg-gui` é a janela de desktop. Os downloads de Windows e
macOS são assinados, então iniciam sem o aviso de desenvolvedor desconhecido. Os de Linux não são,
porque o desktop Linux não tem um equivalente com que assiná-los.

**Com o instalador do Windows.** O `.msi` da mesma página instala a janela e a linha de comando
para todas as contas da máquina, coloca o `tfg` no `PATH` e a janela no menu Iniciar. Ele pede
direitos de administrador.

**Com winget ou Chocolatey, no Windows.** A janela e a linha de comando são dois pacotes, então
instale o que precisar ou os dois:

| | a janela, `tfg-gui` | a linha de comando, `tfg` |
|---|---|---|
| winget | `winget install DonislawDev.TestingFilesGenerator` | `winget install DonislawDev.TestingFilesGenerator.CLI` |
| Chocolatey | `choco install testing-files-generator` | `choco install testing-files-generator-cli` |

Os dois catálogos revisam cada versão, então uma versão nova pode levar alguns dias para chegar
lá.

**Com Docker.** A linha de comando também existe como imagem para Linux, em x64 e Arm. Ela contém
o programa do arquivo da versão publicada e nada mais, e roda sem rede:

```
docker run --rm --network none -v "${PWD}:/work" ghcr.io/donislawdev/tfg:1.0.0 generate --format pdf --size 1mb
```

Os arquivos ficam na pasta atual. No Linux, acrescente `--user "$(id -u):$(id -g)"`, para que a
imagem possa gravar ali e os arquivos sejam seus. No Git Bash do Windows, coloque
`MSYS_NO_PATHCONV=1` antes de `docker`, porque senão o Git Bash transforma `/work` em um caminho
do Windows e a pasta não é montada. Sem nenhuma pasta montada, a execução para com o código de
saída 5 em vez de gravar arquivos que desapareceriam com o contêiner.

**Com npm, para testes em Node.** O pacote
[testing-files-generator](npm/testing-files-generator/README.md) dá ao Playwright, ao Vitest e ao
`node:test` um conjunto de arquivos gerado e o que o sistema sob teste deve fazer com cada
arquivo, e instala o `tfg` da mesma versão para o seu sistema:

```
npm install --save-dev testing-files-generator
npx tfg version
```

Ele existe para Windows e Linux em x64 e Arm, e para macOS em Apple Silicon.

**Com pip, para testes em Python.** O pacote
[testing-files-generator](python/testing-files-generator/README.md) dá ao pytest e ao unittest um
conjunto de arquivos gerado e o que o sistema sob teste deve fazer com cada arquivo, e instala o
`tfg` da mesma versão para o seu sistema. O pytest encontra o plugin sozinho:

```
pip install testing-files-generator
tfg version
```

Se o `tfg` não for encontrado, a pasta em que o pip coloca os programas não está no seu `PATH`, e
`python -m testing_files_generator version` executa o mesmo tfg.

Ele existe para Windows e Linux em x64 e Arm, Alpine incluído, e para macOS em Apple Silicon. O uv
também o instala.

**A partir do código-fonte.** Precisa do Go 1.27.5 ou mais novo, e de mais nada:

```
git clone https://github.com/donislawdev/TestingFilesGenerator
cd TestingFilesGenerator
go build -tags "$(cat .github/build-tags)" ./cmd/tfg
```

**A tag de compilação não é opcional.** O codificador AVIF tem um trecho em assembly que lê além
do fim de um buffer e derruba o processo com alguns tamanhos de imagem, e a tag o desliga. Sem ela
o programa não compila, e avisa isso. Os arquivos que ele produz são os mesmos nos dois casos.

**Em um computador ARM**, como um Mac com Apple Silicon, acrescente
`-gcflags="$(cat .github/build-gcflags)"` ao comando, como fazem os downloads. Sem isso, alguns
poucos arquivos JPEG XL ficam diferentes dos criados em outras máquinas.

O Go não consegue instalar o programa direto do endereço deste repositório, porque o código leva a
sua própria cópia de uma biblioteca. Clone como mostrado acima.

A janela de desktop é um segundo binário,
`go build -tags "$(cat .github/build-tags)" ./cmd/tfg-gui`. Ela desenha com OpenGL e chega a ele
por meio de C, então esse binário precisa de um compilador C e é compilado de forma nativa em cada
sistema. Sem o compilador ele ainda é gerado, mas ao iniciar diz que não tem janela dentro dele e
que tudo está na linha de comando.

A janela precisa do OpenGL 2.1 para desenhar. No Windows, o arquivo compactado traz um
renderizador por software para máquinas cujo driver gráfico não o oferece - Mesa llvmpipe, em uma
pasta `opengl` ao lado de `tfg-gui.exe` - e a janela o usa sozinha quando o driver se recusa: uma
máquina virtual sem aceleração 3D, uma área de trabalho remota, um servidor. Desenhada assim, ela
fica mais lenta e diz isso na tela Sobre. Em uma máquina com driver, a pasta não é usada a menos
que você peça: `tfg-gui --software-gl` carrega o renderizador em qualquer máquina Windows, e é
assim que você vê a janela como uma máquina sem driver a vê. Mantenha a pasta ao lado do programa:
sem ela, e sem um driver, a janela diz o que procurou em uma caixa de diálogo e na saída de erro,
e termina com o código 1. O Linux tem o Mesa no sistema e ao macOS nunca faltou o que a biblioteca
gráfica precisa, então nada parecido vai junto ali, e ali a opção avisa isso e não muda nada. A
linha de comando não precisa de driver gráfico e faz tudo o que a janela faz.

## 🚀 Início rápido

**1. Crie um arquivo.** Um PNG de exatamente dois megabytes:

```
tfg generate --format png --size 2mb --out ./out
```

**2. Crie muitos arquivos.** Dez mil arquivos de log, cada um com um a oito kilobytes, com os
tamanhos sorteados a partir do seed, para que amanhã saia o mesmo conjunto. **Dê a cada execução a
sua própria pasta** - o manifesto é o único registro do que uma execução gravou, então a
ferramenta se recusa a gravar um segundo por cima dele:

```
tfg generate --format log --size-range 1kb-8kb --count 10000 --out ./logs
```

**3. Confira os arquivos e depois os remova.**

```
tfg verify ./logs/manifest.json
tfg cleanup ./logs/manifest.json --yes
```

```
logs matches ./logs/manifest.json: 10000 files checked
```

**4. Crie imagens de espaço reservado para uma página.** Seis imagens de 1200 por 630 que dizem de
`Hero 1` a `Hero 6`, cada uma tão pequena quanto possível:

```
tfg generate --format png --size smallest --count 6 --set content=placeholder --set width=1200 --set height=630 --set "text=Hero {index}" --out ./hero
```

**Os tamanhos são contados de 1024 em 1024**, como no seu gerenciador de arquivos, então `2mb` são
2097152 bytes. Um número simples de bytes também funciona: `--size 2097152`.

## 📁 Formatos que ele gera

Cada um é um **arquivo real daquele formato** - abre no programa a que pertence, no tamanho exato
que você pediu:

| grupo | formatos |
|---|---|
| 📄 **Documentos** | `pdf`, `docx` (Word), `xlsx` (Excel), `pptx` (PowerPoint), `rtf` (Rich Text Format) |
| 🖼️ **Imagens** | `png`, `jpg`, `bmp`, `gif`, `ico`, `svg`, `tiff`, `webp`, `avif`, `jxl` |
| 🩻 **Imagens médicas** | `dicom` (TC, RM, raio X, ultrassom e imagens de uma tela) - o paciente de cada arquivo é inventado |
| 📝 **Texto e marcação** | `txt`, `md`, `csv`, `json`, `xml`, `html`, `log` |
| ⚙️ **Configuração** | `yaml`, `toml`, `ini`, `env` (as variáveis de um arquivo `.env`) |
| 📜 **Scripts** | `ps1` (PowerShell) - cada script só lê os pedidos escritos dentro dele e mostra um resumo, então é seguro executar |
| 🗺️ **Mapas** | `geojson` (RFC 7946) |
| ✉️ **E-mail** | `eml` (RFC 5322 com MIME, com arquivos reais anexados) |
| 📅 **Calendários e contatos** | `ics` (eventos e tarefas do iCalendar), `vcf` (vCard 2.1, 3.0 e 4.0) |
| 💬 **Legendas** | `srt` |
| 🏦 **Arquivos bancários** | `mt940` (extratos de conta SWIFT MT940), `elixir0` (ordens de pagamento polonesas Elixir-0), `nacha` (pagamentos ACH dos EUA) - todos os bancos neles são inventados, e mesmo assim os números passam na verificação que os programas fazem |
| 📊 **Tabelas de dados** | `parquet` (Apache Parquet) |
| 🧬 **Leituras de sequenciamento** | `fastq` |
| 📡 **Telemetria** | `otlp` (traces, logs e métricas do OpenTelemetry como OTLP JSON) |
| 📤 **Corpos de requisição** | `multipart` (um formulário de upload com arquivos reais dentro, como um navegador envia), `json-base64` (um arquivo real em base64 dentro de JSON) - o arquivo é o corpo inteiro da requisição, então o tamanho dele é o que o limite de um servidor conta |
| 🗜️ **Arquivos compactados** | `zip`, `targz` (`.tar.gz`) |
| 🔊 **Áudio** | `wav` |
| 🎞️ **Vídeo** | `webm`, `mp4` (os dois em AV1, sem som) |

Os próximos: `7z`, `mp3`.

A maioria tem configurações próprias - as dimensões de uma imagem, a qualidade do JPEG, o número
de páginas de um PDF, as linhas e colunas de uma planilha, o que vai dentro de um arquivo
compactado. Veja [as configurações de cada formato](#configurações-de-cada-formato).

## 🧪 Presets

Um preset é um conjunto pronto de arquivos que responde a uma pergunta comum em testes, para que
você não precise montar o conjunto. Cada arquivo diz para que serve, e o manifesto diz como o seu
sistema deve reagir a ele:

| preset | a pergunta que ele responde |
|---|---|
| `empty-and-minimal` | Um arquivo válido e tão pequeno quanto o formato permite passa? |
| `filename-handling` | Meu sistema vai guardar, mostrar e devolver um nome de arquivo que ele não esperava? |
| `pdf-intake` | Meu sistema lida com os PDFs que as pessoas realmente enviam? |
| `picture-sizes` | Meu sistema aceita imagens nos tamanhos que telas e plataformas usam? |
| `server-limits` | Meu servidor recusa uma requisição assim que ela passa do limite dele, e conta o formulário em volta do arquivo? |
| `size-boundaries` | Um limite de tamanho é aplicado exatamente onde foi declarado? |
| `tabular-import` | Minha importação de tabelas resiste ao que as ferramentas reais exportam? |
| `text-encoding` | Meu leitor sabe em que codificação um arquivo está, ou está adivinhando? |
| `upload-validation` | Meu formulário de upload aceita o que deve e recusa o resto? |

```
tfg preset show size-boundaries
tfg generate --preset size-boundaries --limit 10mb --out ./limits
```

`show` diz quanto espaço o conjunto ocuparia antes de você criá-lo, e avisa claramente quando um
número é um valor de exemplo nosso e não um limite seu. Por baixo, os presets são receitas
comuns - `tfg preset eject size-boundaries` mostra a receita e você a edita a partir daí. A tela
Presets da janela oferece os mesmos.

## 🤔 O problema que ele resolve

Você está testando um programa que aceita arquivos das pessoas. Mais cedo ou mais tarde você
precisa de:

- um PDF de **exatamente** 10 MB, para descobrir se o limite de upload é real
- os três arquivos em torno desse limite, para pegar erros de um byte a mais ou a menos
- 10.000 arquivos de log, para ver o que a rotina noturna faz quando a pasta é grande
- um ZIP que realmente contém 200 documentos, não um arquivo vazio com a extensão certa
- um arquivo de 4 GB, sem guardar um arquivo de 4 GB no seu repositório
- as **mesmas** fixtures no seu notebook e no servidor de build, byte a byte

Criar um arquivo desses à mão é fácil. Criá-los repetidamente, em tamanhos exatos e em formatos
que realmente abrem em programas reais, é a parte cansativa - e é essa parte que isto substitui.

**Para quem é:** engenheiros de QA, automação de testes e qualquer pessoa cujo código tenha por
trás um formulário de upload, uma rotina de importação, um parser ou uma cota de armazenamento.

## ⭐ O que o torna diferente

Outros geradores param nos bytes. Eles entregam uma pasta, e continua sendo você quem decide o que
cada arquivo deve provar.

Este responde à pergunta que o seu teste realmente faz: **o que deve acontecer quando este arquivo
chega?**

Cada execução grava um `manifest.json` ao lado dos arquivos - uma lista simples de tudo o que ela
produziu e, para cada entrada, o que se espera dela. Digamos que o seu endpoint de upload aceite 1
MB. Peça os três arquivos que ficam bem nesse limite:

```
tfg generate --preset size-boundaries --limit 1mb --spread 1B --format pdf --out ./edges
```

| arquivo | bytes | o seu sistema deve | porque |
|---|---|---|---|
| `1mb_under_1b.pdf` | 1048575 | **aceitá-lo** | está dentro do limite |
| `1mb_at_limit.pdf` | 1048576 | **aceitá-lo** | o próprio limite é permitido |
| `1mb_over_1b.pdf` | 1048577 | **rejeitá-lo** | `size_limit` |

Três arquivos, três respostas diferentes, em um formato que uma máquina consegue ler. O seu teste
lê o manifesto, e você não precisa escrever as verificações à mão:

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

Uma execução a partir de um preset também grava `manifest.instructions.md` - os mesmos dados para
uma pessoa ler: cada arquivo, o que o seu sistema deve fazer com ele e por que ele está no
conjunto.

E onde a resposta certa depende mesmo das suas próprias regras, o manifesto diz `unspecified` em
vez de inventar uma. Um gerador que adivinha produz falhas falsas, e uma suíte de testes que dá
alarme falso acaba desligada.

---

# Referência

Tudo o que a ferramenta faz, em um só lugar.

## 🎛️ Comandos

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

| opção | o que faz |
|---|---|
| `--format <id>` | formato dos arquivos, por exemplo `txt` |
| `--size <size>` | tamanho exato de cada arquivo, como `10mb` ou um número simples de bytes. `smallest` deixa cada imagem tão pequena quanto possível com o `width` e o `height` que você definir |
| `--size-range <a-b>` | um tamanho sorteado de uma faixa para cada arquivo, como `1kb-8kb`. O sorteio vem do seed |
| `--boundary <size>` | três arquivos em torno de um limite: um byte abaixo, o limite, um byte acima |
| `--count <n>` | quantos arquivos produzir. O padrão é `1` |
| `--id <name>` | id do lote. O conteúdo dos arquivos dele vem do id e do seed, então outro id gera outros arquivos. O padrão é `files` |
| `--name <template>` | modelo de nome, por exemplo `invoice_{index:04}.txt` |
| `--send-as <name>` | o nome com que entregar o arquivo ao seu sistema, quando é um nome que nenhum disco guarda, como `../climbed_out.jpg`. O arquivo mantém o próprio nome e o manifesto leva este |
| `--out <dir>` | pasta em que gravar. O padrão é `.` |
| `--number-if-taken` | quando `--out` já contém uma execução anterior, acrescenta esta ao lado dela: cada nome da execução, o do manifesto também, recebe um número como `-2`, e nada do que já estava ali muda. Sem esta opção, uma execução assim é recusada com o código `5`. Um nome que o número deixaria longo demais para um arquivo é recusado com o mesmo código |
| `--replace-last-run` | quando `--out` já contém uma execução, exclui primeiro os arquivos da mais recente e dá os nomes deles a esta, então o mesmo comando volta a dar os mesmos nomes. Só são excluídos os arquivos que aquela execução criou e que ninguém alterou desde então. Se algum deles foi alterado, ou se o sistema não deixa excluí-lo porque está aberto em outro programa, nada é excluído e a execução é recusada com o código `5`. Em uma pasta sem execução anterior, não faz nada |
| `--seed <n>` | o número de que vem cada byte da execução. O mesmo seed gera os mesmos arquivos |
| `--set <k>=<v>` | uma configuração do formato, pode ser repetida: `--set width=1920 --set height=1080` |
| `--damage <name>` | danifica os arquivos de propósito, pode ser repetida e é aplicada na ordem. Execute `tfg damage` para ver a lista |
| `--expected <outcome>` | `accept`, `reject`, `sanitize` ou `unspecified` |
| `--expected-reason <r>` | por que esse resultado, da lista fechada mais abaixo |
| `--preset <id>` | cria o conjunto que uma pergunta de teste com nome pede |
| `--clean` | desliga o rótulo que descreve o arquivo e é gravado dentro de cada um |
| `--dry-run` | conta e mostra, não grava nada |
| `--json` | grava o manifesto na saída padrão |
| `--memory <m>` | quanta memória a execução pode usar: `auto` (o padrão, metade do que este computador dá ao programa), um tamanho como `8gb`, ou `off` para não ter limite. As imagens esperam por espaço em vez de ficarem todas na memória ao mesmo tempo, e um plano maior que isso é recusado antes de gravar qualquer coisa. Quando uma execução chega perto dessa quantidade, o programa libera memória com mais frequência, e isso a deixa mais lenta. Uma execução que precisa de mais memória ainda assim a recebe. Com `auto`, um plano de até 2,0 GB nunca é recusado. Também em `validate` e `preset show` |

### `tfg validate`

```
tfg validate <recipe.yaml> [--json] [--memory <m>]
```

Verifica uma receita e não grava nada. Aponta **todos** os problemas de uma vez, não só o
primeiro, e cada um nomeia a configuração a que se refere. Mostra um hash da receita na sua forma
normalizada - o mesmo hash que vai para o manifesto.

### `tfg verify`

```
tfg verify <manifest.json> [--against <dir>] [--json]
```

Aponta os arquivos que faltam, os que ninguém pediu e os que tiveram o conteúdo alterado.
`--against` escolhe outra pasta - por padrão ele verifica a que contém o manifesto.

### `tfg cleanup`

```
tfg cleanup <manifest.json> [--yes] [--force] [--with-manifest] [--against <dir>] [--json]
```

Remove o que o manifesto lista e **nada mais**. Sem `--yes` ele não apaga nada e mostra o que
removeria. Um arquivo cujo conteúdo mudou desde que foi gravado é deixado como está e apontado,
porque pode não ser nosso - `--force` remove esses também. `--with-manifest` remove ainda o
manifesto e as instruções ao lado dele, depois que nenhum arquivo da lista restar. A lista
mostrada sem `--yes` também os inclui.

### `tfg recipe fmt`

```
tfg recipe fmt <recipe.yaml> [-w] [--check]
```

Mostra uma receita na sua forma normalizada, com os comentários mantidos. `-w` a grava de volta no
arquivo, e `--check` não mostra nada e termina com o código `3` quando a forma não é a
normalizada - útil em um hook de pre-commit. Ele não diz se a receita é **válida**, para isso
existe o `tfg validate`.

### `tfg preset`

```
tfg preset list [--json]              what this build offers
tfg preset show <id> [--json]         what it takes and what it would produce
tfg preset eject <id> -o my.yaml      the recipe it stands for, to edit
```

`-o` grava a receita byte a byte como ela seria mostrada, e recusa um arquivo que já existe.
`tfg preset eject <id> > my.yaml` faz o mesmo no cmd, no bash e no PowerShell 7. O Windows
PowerShell 5.1 a salva em UTF-16, que o `tfg` se recusa a ler, então ali use `-o`.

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

Pequenas utilidades para arquivos que você já tem, ao lado do gerador. Cada ferramenta também está
na aba Ferramentas da janela, com as mesmas configurações. A primeira calcula a soma de
verificação de um arquivo - md5, sha1, sha256, sha512 ou crc32, sha256 se você não pedir outra - e
a compara com uma que você recebeu, reconhecendo o algoritmo pelo comprimento. Uma soma que não
confere termina com o código 7, como no `tfg verify`. crc32 é a que o ZIP e o PNG usam, não a que
o `cksum` mostra.

`checksum-write` grava a soma de verificação de cada arquivo de uma pasta em SHA256SUMS, ao lado
deles, com os mesmos bytes que o `sha256sum` grava, e nunca por cima de um que já existe.
`checksum-check` verifica cada arquivo que um arquivo de somas lista, na pasta em que esse arquivo
está. Os arquivos que ele não lista não são verificados, como no `sha256sum -c`, e um caminho que
sai dessa pasta é recusado em vez de lido.

`archive-scan` olha dentro de um arquivo ZIP, TAR, TAR.GZ ou gzip sem descompactá-lo e diz se é
seguro descompactar: nenhuma entrada gravada fora da pasta, nenhum link, nenhum dispositivo,
nenhum par de nomes que caia no mesmo arquivo, nenhum nome que um sistema não consiga gravar, nada
feito para explodir e nada danificado. As armadilhas conhecidas como zip slip e zip bomb estão
entre elas. Os arquivos compactados dentro dele - um ZIP em um ZIP, um JAR em um WAR, um DOCX em
um TAR - são lidos do mesmo jeito, na memória, até 16 níveis, e uma armadilha em um deles é uma
armadilha no todo: um programa que descompacta tudo o que há dentro descompacta esses também. Um
arquivo compactado interno com mais de 256 MB, ou maior que o que resta dessa quantidade enquanto
os que estão em volta dele são mantidos na memória, ou de um tipo que esta ferramenta não lê, é
indicado como não verificado. `--unpacked_limit 500mb` também aponta um arquivo que,
descompactado, ocupa mais do que isso, contando os que estão dentro dele. Se for seguro, termina
com o código 0, e se algo for encontrado, com 7. O relatório lista 100 ocorrências de cada tipo e
conta o resto, e o que a ferramenta mantém na memória tem um teto, seja qual for o conteúdo do
arquivo.

`duplicates` percorre pastas e mostra os arquivos cujo conteúdo é exatamente o mesmo, seja qual
for o nome deles, com o espaço que as cópias ocupam. Uma pasta inteira que está ali duas vezes
ocupa uma só linha. Ela só lê, então remover cópias fica por sua conta. Arquivos ocultos, links,
arquivos vazios e arquivos que estão só na nuvem ficam de fora e são contados. Um arquivo que não
pode ser lido é nomeado, e a execução termina então com o código de saída 8. `--kind pictures`
olha só imagens, e `--at_least 1mb` mostra só as cópias que ocupam um espaço que vale a pena. Em
um Mac, uma cópia feita no Finder pode compartilhar o espaço com o original, então removê-la pode
liberar menos do que a tabela diz.

`photo-fit` grava uma cópia menor de cada foto, e as fotos ficam como estão. A cópia de
`holiday.jpg` é `holiday-smaller.jpg`, ao lado dela, e as cópias de uma pasta inteira vão para
`smaller` dentro dessa pasta. Um nome já usado recebe um número, como `smaller-2`. Sem
configurações, cada cópia fica tão pequena quanto possível sem uma diferença que se veja.
`--limit 2mb` mantém cada cópia abaixo de um tamanho, para um formulário ou uma caixa de e-mail
que recusa as maiores, e `--longest_side 1920` deixa o lado maior com esse número de pixels. Ela
lê JPG, PNG, WebP, AVIF, JPEG XL, TIFF, BMP e GIF, e grava JPG, PNG, AVIF ou JPEG XL, conforme
`--save_as`. As cópias não levam local, data nem câmera. Fotos HEIC, RAW de câmera e HDR, e
arquivos com mais de uma imagem, são recusados com uma indicação do que fazer. Uma foto que não
pode ser lida é nomeada, e a execução termina então com o código de saída 8. Nada sai do seu
computador.

`api-requests` escreve as requisições que enviam para a sua API os arquivos que um manifesto
lista, para curl, Postman, Bruno, k6 ou JMeter. Ela mesma não envia nada, e o endereço só vai para
o que ela escreve: um arquivo ou, para o Bruno, uma pasta com um arquivo por requisição. Ela
mostra o comando que as executa. Um arquivo que não está mais no disco, ou que a ferramenta
escolhida não consegue enviar, fica de fora e é nomeado.

Com `--method POST`, o padrão, cada arquivo vai no campo de formulário `file` com o nome que o
manifesto dá a ele, e `--field` indica outro campo. Com `--method PUT` o corpo é só o arquivo. Os
arquivos dos formatos `multipart` e `json-base64` já são corpos de requisição inteiros, então vão
como estão com qualquer um dos dois métodos.

Um status 2xx conta como arquivo aceito, e 400, 413, 415 ou 422 como arquivo recusado. Mude isso
com `--accept` e `--reject`. 401, 403, 404, 429 e 5xx são falhas com a causa indicada, porque não
dizem nada sobre o arquivo. Um arquivo cuja resposta o manifesto deixa para as regras da sua
aplicação é enviado sem verificação e listado como não julgado.

Com `--auth bearer` as requisições leem um token da variável de ambiente `TFG_API_TOKEN` quando
são executadas, e o token nunca é gravado no que esta ferramenta escreve. O Newman e o Bruno o
recebem na própria linha de comando, como `--env-var TFG_API_TOKEN=<token>`.

Postman, Bruno, k6 e JMeter verificam cada resposta no próprio relatório. Com curl e k6, guarde o
que eles mostram e passe para `api-judge`, com os mesmos `--accept` e `--reject`. Ela termina com
o código 7 quando um arquivo não recebeu a resposta que o manifesto espera.

### `tfg damage`

```
tfg damage [--json]      every damage, with the smallest file it takes and its settings
tfg damage <id>          what one damage does to the bytes, what it takes, and where the
                         outcome depends on your system
```

Um arquivo danificado sai com **exatamente** o tamanho que você pediu. Essa é a terceira pergunta
que um validador de upload faz - se ele abre - e, até os danos chegarem, todo arquivo que esta
ferramenta gravava era bem formado por definição. Três danos funcionam com qualquer formato:

| dano | o que faz |
|---|---|
| `zero-head` | sobrescreve os primeiros bytes com zeros (`bytes`, 8 se você não disser outra coisa) |
| `truncate` | corta o final, como um upload interrompido deixa um arquivo (`missing`, a porcentagem do arquivo inteiro que falta, 50 se você não disser outra coisa) |
| `append-junk` | grava bytes aleatórios depois do final (`bytes`, 64 se você não disser outra coisa) |

Outros cinco quebram uma parte da estrutura de um PDF e não mudam mais nada, então o arquivo
mantém o tamanho e todos os outros bytes:

| dano | o que faz |
|---|---|
| `pdf-xref-offsets` | desloca em um byte cada entrada da tabela de referências cruzadas |
| `pdf-startxref` | faz a linha startxref apontar para o início do arquivo, onde não há tabela |
| `pdf-eof-marker` | muda o `%%EOF` final para `%%EOX` |
| `pdf-stream-length` | deixa errado o comprimento que o primeiro stream declara |
| `pdf-missing-pages` | faz o catálogo apontar para uma árvore de páginas que o arquivo não tem |

Eles só funcionam em arquivos PDF. `tfg damage` mostra `Only for: pdf` embaixo de cada um e
`tfg damage --json` traz `formats`. Uma execução que pede um deles em outro formato é recusada
antes de gravar qualquer coisa, com o código de saída 4 quando o dano vem de `--damage` e 3 quando
vem de uma receita. A lista de danos da janela mostra só os que o formato escolhido aceita. Os
leitores de PDF reconstroem uma tabela de referências cruzadas quebrada e leem um arquivo sem
`%%EOF`, então para os quatro primeiros o manifesto diz que o resultado depende do seu sistema.
Todo leitor recusa um PDF sem páginas, então para `pdf-missing-pages` ele espera uma rejeição.

Quando o dano quebra as regras do formato, o manifesto registra que se espera que o arquivo seja
rejeitado, com certeza. Onde os leitores divergem - um texto cortado ainda é texto, e a maioria
dos visualizadores ignora bytes depois do final de um PNG - ele diz que o resultado é
`unspecified` e depende do seu sistema, oferece as duas respostas em `policy_options` e explica o
motivo em `detail`. `tfg damage <id>` lista esses formatos, e `tfg damage --json` os traz como
`policy_dependent`. Uma entrada com `settings` vale só para arquivos criados com esses valores, e
uma com `damage_settings`, só para esses valores do próprio dano: os programas não olham os quatro
primeiros bytes de um arquivo Parquet, então `zero-head:bytes=4` depende do seu sistema e mais
zeros são sempre recusados.

Use-os com `tfg generate --damage <id>`, que pode ser repetida e é aplicada na ordem dada, ou com
a chave `damage` de um lote em uma receita:

```
tfg generate --format png --size 20kb --count 10 --damage zero-head:bytes=16 --out ./zero-head-16
tfg generate --format zip --size 5mb --damage truncate:missing=30 --out ./cut
```

Em uma receita, um dano é o nome dele, ou o nome em `type` com as configurações ao lado:

```yaml
targets:
  - id: cut
    format: zip
    size: 5mb
    damage:
      - type: truncate
        missing: 30
```

Um arquivo danificado nomeia o dano no rótulo, ao lado do tamanho que ele tem no disco:
`tfg - txt - 10485760 B - damage truncate:missing=50 - seed c2a547b2`. Assim, dois textos cortados
em proporções diferentes podem ser distinguidos pela primeira linha, embora o texto depois dela
seja o mesmo. Uma imagem ou um vídeo desenha o rótulo sem o tamanho,
`tfg - png - damage zero-head:bytes=16 - seed c2a547b2`, então uma imagem de certa largura e
altura é a mesma imagem em qualquer tamanho que você pedir. Uma lista longa de danos nomeia os
primeiros e quantos mais existem, e o manifesto lista todos. O rótulo continua sendo gravado antes
do dano, então o dano pode sobrescrevê-lo, e o manifesto não promete que ele esteja ali.

`truncate` remove do conteúdo a mesma porcentagem que remove do arquivo: `missing=50` deixa mais
ou menos a metade de cima da imagem de um PNG, metade do som de um WAV ou metade das linhas de um
texto, como faz um upload interrompido. Um arquivo de poucos kilobytes cortado em 1% ou 2% pode
perder menos conteúdo que isso, ou nenhum quando o corte cai no que o formato coloca depois do
conteúdo, como a lista de arquivos de um ZIP. O manifesto diz onde cada corte caiu: a entrada
`truncate` traz `cut`, com `in` (`content`, `padding`, `structure` ou `end`) e
`content_kept_bytes`, e também `content_bytes`, o comprimento do conteúdo do arquivo inteiro, onde
ele é conhecido. Um corte no preenchimento recebe ainda a nota `cut_in_padding`.

O menor arquivo em que um dano pode ser aplicado depende das configurações dele, então a coluna é
medida com os valores padrão. Peça menos que isso e a execução é recusada antes de gravar qualquer
coisa, indicando um tamanho que funcionaria. Uma configuração fora do que o dano aceita, como
`truncate:missing=95`, também é recusada antes de gravar qualquer coisa, e a execução termina com
o código 2.

Pedir `--expected accept` junto de um dano que quebra as regras do formato também é recusado,
porque nada que siga essas regras aceita o arquivo. Onde o resultado depende do seu sistema,
`accept` é permitido e registra a sua regra. Escreva `sanitize` se o sistema sob teste deve
consertar o arquivo, ou `unspecified` se é essa a pergunta que você está fazendo - os dois, e
`reject`, funcionam como sempre. `truncate` colocado depois de `append-junk` é recusado, porque
cortaria os bytes acrescentados, e também um dano que muda o comprimento de um arquivo compactado
cujo tamanho vem do que ele contém. Um dano de PDF listado com `truncate` ou `zero-head` é
recusado pelo mesmo motivo: qualquer um dos dois poderia cortar ou sobrescrever a parte que ele
quebra. O mesmo vale para um dano de PDF listado duas vezes, porque o segundo pode devolver ao
lugar os bytes que o primeiro quebrou.

## 📜 Receitas

Uma receita é um arquivo YAML que descreve uma execução inteira. Versione-a ao lado dos seus
testes, e as fixtures deixam de ser binários no seu repositório:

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

### Chaves do nível superior

| chave | significado |
|---|---|
| `version` | versão do esquema da receita. `1` |
| `seed` | o número que torna uma execução repetível. Mesmo seed, mesmos bytes |
| `defaults.label` | grava dentro de cada arquivo o rótulo que o descreve. O padrão é `true` |
| `targets` | a lista de lotes a produzir. Veja abaixo |
| `extends` | um preset em que se basear, como `preset:size-boundaries`. Os arquivos dele vêm primeiro e os seus `targets` são acrescentados depois. Veja [Partir de um preset](#partir-de-um-preset) |
| `with` | os parâmetros do preset, escritos como nas opções: `limit: 5mb`, `spread: 1B,1kb,1mb`, `format: png`. Um que falte usa o valor padrão, e o manifesto diz isso |
| `output.dir` | para onde vão os arquivos e o manifesto. Um caminho relativo é lido a partir da pasta em que você executa o comando, não da pasta em que a receita está |
| `output.manifest` | nome do arquivo de manifesto. O padrão é `manifest.json` |

Então uma receita guardada em `recipes/` com `dir: out` grava em `out` ao seu lado, não ao lado da
receita. Dê um caminho absoluto, ou `--out`, quando quiser que ele seja fixo.

### Chaves de cada lote

| chave | significado |
|---|---|
| `id` | dá nome ao lote, e é dele que os seeds são derivados |
| `format` | um dos formatos abaixo |
| `count` | quantos arquivos. O padrão é `1` |
| `size` | tamanho exato de cada arquivo, ou `smallest` para uma imagem com `width` e `height` definidos |
| `size-range` | um tamanho sorteado de uma faixa para cada arquivo, como `1kb-8kb` |
| `boundary` | três arquivos em torno de um limite: abaixo, no limite, acima |
| `contains` | para arquivos compactados: entradas com `format`, `count` e `size` |
| `name` | modelo de nome, como `invoice_{index:04}.pdf` |
| `send-as` | o nome com que entregar estes arquivos ao seu sistema, quando é um nome que nenhum disco guarda, como `../climbed_out.jpg` |
| `label` | substitui `defaults.label` para este lote |
| `damage` | danifica os arquivos de propósito, uma lista aplicada na ordem. Veja [`tfg damage`](#tfg-damage) |
| `group` | um rótulo levado para o manifesto, para agrupar nos relatórios |
| `purpose` | para que servem os arquivos, com as suas palavras. Vai para o manifesto e para as instruções gravadas ao lado dele |
| `properties` | as configurações próprias do formato. Veja a tabela abaixo |
| `expected` | o que o seu sistema deve fazer com estes arquivos |

**Cada lote precisa de exatamente um destes: `size`, `size-range`, `boundary` ou `contains`.**
Dois deles é um erro, e nenhum também.

### Declarar o que se espera

Forma curta, quando o resultado basta:

```yaml
expected: accept
```

Forma longa, quando o motivo importa:

```yaml
expected:
  outcome: reject
  reason: size_limit
```

**Resultados:** `accept`, `reject`, `sanitize`, `unspecified`.

**Os motivos** são uma lista fechada, para que um relatório possa agrupar por eles:

`content_malformed`, `count_limit`, `dimensions_limit`, `duplicate`,
`encoding_invalid`, `extension_rule`, `filename_invalid`, `filename_too_long`,
`filename_traversal`, `malware_signature`, `mime_mismatch`, `nesting_depth`,
`none`, `size_limit`, `size_zero`.

Um motivo nomeia **a regra em jogo**, não o veredito. É por isso que o mesmo motivo pode
acompanhar qualquer um dos resultados - um arquivo um byte abaixo de um limite é `accept`, e a
regra de que ele trata continua sendo `size_limit`.

### Partir de um preset

Uma receita pode partir do conjunto de um preset e acrescentar os próprios arquivos:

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

É a mesma execução que `tfg preset eject size-boundaries --limit 5mb --format png` com o lote
extra escrito embaixo, byte a byte. O arquivo é mais curto, diz a que pergunta o conjunto
responde, e o manifesto registra o preset em `run.preset`, com os parâmetros que você não informou
listados como `defaulted`. Um lote cujo `id` o preset já usa é recusado, nunca substituído em
silêncio. Uma receita com `extends` e sem `targets` próprios é válida, e é assim que a execução de
um preset é versionada em um repositório. `--limit` e as outras opções de preset não se aplicam
junto de um arquivo de receita, e o lugar delas é o `with` da receita.

### Ainda não disponível

Estas chaves são reconhecidas e **recusadas com uma mensagem que diz isso**, nunca ignoradas em
silêncio: `policy`, `engine`, `defaults.fill`, `fill` em um lote, `output.split_threshold`.
`extends` nomeia um preset e, por enquanto, nada mais, então uma receita não pode partir de outro
arquivo.

## 📁 Os formatos em detalhe

Os formatos estão listados perto do início deste arquivo. Cada um é produzido em um tamanho exato
e conferido com leitores independentes antes de ser publicado - um PNG é aberto e os seus pixels
comparados, um DOCX é lido por três bibliotecas diferentes, um arquivo compactado é extraído.

```
tfg formats           # every format, with fidelity, determinism and smallest size
tfg formats png       # what a single format accepts
```

### Configurações de cada formato

Defina-as com `--set key=value` na linha de comando, ou em `properties:` em uma receita.
`tfg formats <id>` mostra a faixa ou a lista de valores permitidos de cada uma:

| formato | configurações |
|---|---|
| `pdf` | `pages`, `page_size`, `orientation`, `rotate`, `pdf_version`, `compression`, o conteúdo das páginas `content`, `blank_pages` e `images`, os formulários e links `form_fields`, `bookmarks`, `links`, os arquivos anexados `attachments`, `attachment_format`, `attachment_size`, o bloqueio `encryption`, `password`, `owner_password`, `permissions`, e as propriedades do documento `title`, `author`, `subject`, `keywords`, `creator`, `producer`, `created`, `modified` |
| `png` | `width`, `height`, `content`, `text`, `background`, `foreground`, `guides` |
| `bmp`, `tiff`, `webp` | `width`, `height` |
| `gif` | `width`, `height`, `frames` |
| `jpg` | `width`, `height`, `quality`, `content`, `text`, `background`, `foreground`, `guides` |
| `avif`, `jxl` | `width`, `height`, `quality` |
| `ico` | `width`, `height`, `embed` |
| `wav` | `sample_rate`, `bit_depth`, `channels`, `content` |
| `webm`, `mp4` | `width`, `height`, `duration`, `change_interval`, `frame_rate`, `keyframe_interval`, `quality` |
| `zip` | `entries`, `entry_format`, `entry_size`, `compression`, `depth`, `directory_entries`, `password`, `encryption` |
| `targz` | `entries`, `entry_format`, `entry_size`, `compression`, `depth`, `directory_entries`, `entry_mode`, `entry_owner` |
| `docx` | `paragraphs` |
| `xlsx` | `rows`, `columns` |
| `pptx` | `slides` |
| `rtf` | `characters`, `text_encoding`, `elements`, `nesting`, `links`, `inline`, `inline_format`, `inline_size`, `picture_data` |
| `csv` | `delimiter`, `line_ending`, `header`, `quote_style`, `columns` |
| `log` | `entry_format`, `timestamps`, `rate`, `methods`, `status_mix`, `level_mix`, `ip_version`, `line_ending` |
| `txt`, `md`, `xml` | `encoding`, `bom` |
| `json` | `formatting` |
| `geojson` | `geometry`, `formatting`, `precision`, `altitude`, `vertices`, `holes`, `winding`, `antimeridian`, `unlocated`, `ids`, `bbox` |
| `multipart` | `files`, `file_format`, `file_size`, `field`, `filename_style`, `part_type`, `line_endings` |
| `json-base64` | `file_encoding`, `file_format`, `field`, `name_field`, `type_field` |
| `otlp` | `signal`, `formatting`, `batch`, `start`, `rate`, `depth`, `status_mix`, `level_mix`, `trace_context`, `metric_kind`, `temporality`, `exemplars`, `interval`, `id_encoding`, `enum_encoding`, `key_case`, `large_numbers`, `bom`, `time_order`, `end_before_start`, `empty_envelope`, `body`, `non_finite` |
| `eml` | `body`, `layout`, `text_encoding`, `charset`, `headers`, `recipients`, `line_endings`, `attachments`, `attachment_format`, `attachment_size`, `filename_style`, `message_depth`, `inline`, `inline_format`, `inline_size` |
| `svg` | `width`, `height`, `content`, `text`, `background`, `foreground`, `guides` |
| `html` | `structure`, `nesting`, `characters`, `elements`, `links`, `bom`, `formatting`, `styles`, `inline`, `inline_format`, `inline_size` |
| `ini` | `assignment`, `comments`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `env` | `quote_style`, `export`, `letters`, `line_ending`, `bom`, `pitfall` |
| `ics` | `component`, `times`, `recurrence`, `attendees`, `alarm`, `letters`, `line_ending`, `pitfall` |
| `vcf` | `version`, `phones`, `photo`, `letters`, `line_ending`, `pitfall` |
| `srt` | `cue_lines`, `tags`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `fastq` | `read_length`, `layout`, `quality_scores`, `read_names`, `trimmed`, `unknown_bases`, `line_ending`, `pitfall` |
| `mt940` | `details`, `envelope`, `currency`, `statement_entries`, `line_ending`, `code_page`, `pitfall` |
| `elixir0` | `orders`, `payment_date`, `line_ending`, `code_page`, `pitfall` |
| `nacha` | `sec_code`, `direction`, `addenda`, `batch_entries`, `payment_date`, `line_ending`, `pitfall` |
| `parquet` | `compression`, `group_rows`, `nulls`, `timestamp_type`, `dictionary`, `letters`, `pitfall` |
| `ps1` | `interaction`, `exit_code`, `run_seconds`, `streams`, `requires`, `letters`, `line_ending`, `encoding`, `bom`, `pitfall` |
| `dicom` | `modality`, `transfer_syntax`, `width`, `height`, `frames`, `study`, `patient`, `letters`, `pitfall` |
| `yaml`, `toml` | nenhuma nesta versão - o documento tem uma forma fixa, e a única coisa que se pode pedir é um tamanho |

```
tfg generate --format jpg --size 500kb --set width=1920 --set height=1080 --set quality=85 --out ./photos
```

**Peça um tamanho que um formato não consegue alcançar e você recebe um erro, nunca um arquivo do
tamanho errado.** A mensagem nomeia o formato, o menor tamanho possível, o motivo desse mínimo e o
que fazer. `tfg formats` lista todos os mínimos.

**Um arquivo compactado ou PDF com senha é uma fixture, não uma proteção.** `password` e
`encryption` produzem um arquivo que leitores reais abrem com uma senha, e é isso que o torna útil
para testar um deles. Ele não oferece confidencialidade: o bloqueio é calculado a partir do seed
da execução e da senha, para que a mesma receita gere o mesmo arquivo em todas as máquinas, e as
senhas são gravadas no manifesto ao lado do arquivo para que um teste possa abri-lo.

## 🧾 O manifesto

É gravado ao lado dos arquivos no fim de cada execução, inclusive de uma que foi interrompida. Uma
entrada por arquivo:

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

`recipe_hash` é acrescentado quando a execução veio de uma receita, e `preset` e `overrides`
quando ela veio de um preset - assim, um manifesto sempre pode ser rastreado até o que o produziu.

Cada entrada também leva `target_id`, o id do lote da receita que produziu o arquivo, e
`summary.by_target` conta os arquivos de cada lote. Uma receita com vários lotes pode, portanto,
ser conferida lote a lote sem ler nomes de arquivos.

Um arquivo cujo teste é um nome que nenhum disco guarda, como `../climbed_out.jpg`, é gravado com
um nome comum, e a entrada dele leva o outro em `send_as`. Envie o arquivo com esse nome. O `tfg`
nunca o usa como caminho: `verify` e `cleanup` se guiam só por `path`.

## 🖥️ A janela de desktop

O mesmo motor com uma janela em cima, para os testes que não são feitos com scripts. Não é uma
versão reduzida: um teste compara as duas interfaces recurso por recurso, e tudo o que só uma
delas faz precisa ser declarado e justificado em vez de se afastar sem ninguém notar.

Seis telas - um lote, presets, vários lotes de uma vez, ferramentas, preferências e sobre. Ela
mostra quanto uma execução ocuparia antes de gravar qualquer coisa, informa o progresso enquanto
trabalha e pode ser cancelada no meio sem deixar um arquivo gravado pela metade. Preferências diz
o que a janela guarda entre as execuções e tem os interruptores dos [assistentes de
IA](#-assistentes-de-ia-mcp).

A janela fala 19 idiomas: alemão, chinês simplificado, chinês tradicional, coreano, espanhol,
francês, holandês, indonésio, inglês, italiano, japonês, polonês, português do Brasil, romeno,
russo, tcheco, turco, ucraniano e vietnamita. Ela abre no idioma do seu sistema quando ele é um
desses, e em inglês nos outros casos. Em Preferências você pode escolher outro. Só a janela muda
de idioma - os arquivos, as receitas, os manifestos e a linha de comando não. Japonês, coreano e
chinês são desenhados com uma fonte do seu sistema, então um sistema sem ela mostra pontos de
interrogação no lugar das letras.

Uma pasta solta sobre a janela vira a pasta de saída, e na tela Ferramentas um arquivo ou uma
pasta que você soltar vai para o campo da ferramenta escolhida, como se você o escolhesse com
Escolher... Solte um de cada vez. O que o campo não aceita é recusado com uma frase embaixo dele,
e o campo mantém o que tinha.

Você pode gerar na mesma pasta de saída quantas vezes quiser. Uma execução em uma pasta que já
contém uma anterior é acrescentada ao lado dela: cada nome da execução, o do manifesto também,
recebe um número, como `files-2_0001.pdf` e `manifest-2.json`, e nada do que já estava ali muda. O
interruptor, Adicionar ao lado das execuções anteriores, fica embaixo da pasta de saída e
permanece ligado a menos que você o desligue. Com ele desligado, uma execução assim é recusada,
como na linha de comando sem `--number-if-taken`.

Copiar comando, nas telas Um lote, Presets, Vários lotes e Ferramentas, coloca na área de
transferência o comando `tfg` que faz o que a tela faria, então um conjunto que você encontrou na
janela pode ir para um script ou um pipeline. Em Vários lotes ele copia dois comandos: um salva a
receita da tela como `tfg-recipe-<12 characters>.yaml` na pasta em que o terminal está aberto, e o
outro executa `tfg generate` nesse arquivo. O nome vem da própria receita, então colar os mesmos
comandos de novo grava o mesmo arquivo. Ele é escrito para PowerShell no Windows e para bash ou
zsh no macOS e no Linux. Começa com `tfg` quando um terminal o encontra por esse nome, ou com o
caminho completo de um `tfg` ao lado da janela quando é ali que ele está, e a janela avisa quando
não encontra nenhum dos dois. Um valor com aspas duplas precisa do PowerShell 7.3 ou mais novo, e
não do Windows PowerShell 5.1, e a janela também avisa isso. As configurações que a janela
recusaria são recusadas aqui também, embaixo dos campos delas, e nada é copiado.

Abrir receita, na tela Vários lotes, lê um arquivo de receita para o formulário, para que você
possa examinar um conjunto, mudá-lo e executá-lo. Um arquivo que a tela não consegue abrir é
recusado com os motivos, e o formulário fica como estava.

<p>
  <img src="web/public/assets/window/single-batch.png" width="49%" alt="A tela Um lote da janela: um formato, um tamanho, quantos arquivos, um dano e para onde eles vão">
  <img src="web/public/assets/window/presets.png" width="49%" alt="A tela Presets da janela, com a pergunta que o preset escolhido responde e o que ele costuma encontrar">
</p>
<p>
  <img src="web/public/assets/window/several-batches.png" width="49%" alt="A tela Vários lotes da janela, em que cada lote tem o próprio formato, tamanho e dano, com o botão Abrir receita no topo">
  <img src="web/public/assets/window/tools.png" width="49%" alt="A tela Ferramentas da janela, em que a soma de verificação de um arquivo confere com a que foi comparada">
</p>

## 🤖 Assistentes de IA (MCP)

`tfg mcp` é um servidor MCP local. Conecte-o ao Claude, Copilot, Codex, Gemini CLI ou a outro
aplicativo de assistente e diga de quais arquivos o seu teste precisa, por exemplo "cinco faturas
em PDF de 300 KB e um PNG logo acima do nosso limite de 10 MB". O assistente mostra o plano e
depois cria os arquivos com o manifesto, ou dá a você uma receita para executar.

Nada funciona até você permitir. Crie uma pasta para os arquivos de teste, abra-a e adicione o
texto do seu aplicativo:

```
mkdir test-files
tfg mcp allow act --folder ./test-files
tfg mcp config claude-code
```

| comando | o que faz |
|---|---|
| `tfg mcp allow read [--folder <dir>]` | deixa os assistentes perguntarem o que pode ser criado, planejarem e lerem arquivos na pasta |
| `tfg mcp allow act [--folder <dir>]` | deixa que eles também criem arquivos na pasta |
| `tfg mcp config <app>` | mostra o texto que adiciona o servidor a um aplicativo e onde colocá-lo. Sem um aplicativo, lista os que conhece |
| `tfg mcp status [--json]` | diz o que está permitido agora |
| `tfg mcp deny [act] [--folder <dir>]` | retira a permissão: tudo, só a criação de arquivos, ou uma pasta |
| `tfg mcp` | o próprio servidor, que o aplicativo inicia |

A janela tem os mesmos interruptores em Preferências, Assistentes de IA.

- **Ele fica no seu computador.** O aplicativo inicia o `tfg` ali e fala com ele diretamente.
  Nenhuma porta é aberta e nenhuma conexão é feita.
- **Ele trabalha só nas pastas que você abre.** Um caminho ou um link que leve para fora delas é
  recusado, e também abrir a sua pasta pessoal ou um disco inteiro.
- **Ele nunca sobrescreve um arquivo**, e só pode remover os que ele mesmo criou na mesma sessão,
  depois de mostrar a lista.
- **O que o assistente lê vai para a empresa que o mantém.** Nomes de arquivos, planos e
  manifestos passam a fazer parte da sua conversa, então abra uma pasta com arquivos de teste, não
  uma com dados de clientes.

[Os assistentes de IA no site](https://testingfilesgenerator.donislawdev.com/docs/mcp/) (em
inglês) lista todas as ferramentas do servidor e a configuração de cada aplicativo.

## ⚙️ Uso em CI

Ele foi feito para isso. Cada final tem o próprio código de saída, a saída para máquinas vai para
a saída padrão, e uma execução que falhou não mostra nada ali:

| código | significado |
|---|---|
| `0` | tudo funcionou |
| `1` | um erro inesperado dentro da ferramenta |
| `2` | comando ou opção errados |
| `3` | a receita não é válida |
| `4` | o formato não consegue fazer o que foi pedido |
| `5` | uma leitura ou gravação falhou |
| `6` | não há espaço suficiente em disco |
| `7` | `verify` encontrou uma diferença, ou uma ferramenta encontrou o que procura: uma soma de verificação diferente, um arquivo compactado que não é seguro descompactar, uma resposta que o manifesto não espera |
| `8` | a execução terminou, mas nem tudo foi produzido |
| `130` / `143` | interrompida com Ctrl+C, ou parada por um sinal |

```yaml
- name: build the fixtures
  run: tfg generate fixtures.yaml --out ./fixtures

- name: run the tests
  run: pytest tests/

- name: nothing moved
  run: tfg verify ./fixtures/manifest.json
```

Uma receita inválida **não grava nenhum arquivo** e aponta todos os problemas de uma vez, cada um
com a configuração a que se refere. Uma execução parada com Ctrl+C ainda deixa um manifesto, e
nunca um arquivo gravado pela metade.

### No GitHub Actions

Em um runner Linux, a imagem Docker não precisa de etapa de instalação:

```yaml
- name: build the fixtures
  run: docker run --rm --network none --user "$(id -u):$(id -g)" -v "$PWD:/work" ghcr.io/donislawdev/tfg:1.0.0 generate fixtures.yaml --out fixtures
```

Indique a versão em vez de `latest`, para que a mesma receita gere os mesmos bytes também no mês
que vem.

Os runners de Windows e macOS não conseguem executar essa imagem. Neles, baixe o arquivo
compactado para o runner, confira-o e coloque-o no PATH. Todas as etapas seguintes, em qualquer
shell, passam a ter o `tfg`. A soma de verificação diz que o arquivo chegou inteiro, e a
attestation diz que foi o workflow de publicação deste projeto que o criou. Essa attestation é
feita sobre os arquivos como são publicados, depois de assinados, e é por isso que o comando
nomeia o predicado SPDX. No macOS isso precisa de um runner com Apple Silicon, como
`macos-latest`, porque é a única versão para Mac que existe.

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

### Um script do PowerShell precisa de mais uma linha

O PowerShell não repassa o código de saída de um programa para fora de um arquivo `.ps1`. Execute
um com `-File` e o script responde `0` mesmo quando a ferramenta dentro dele recusou o trabalho,
então um build que deveria ficar vermelho fica verde:

```powershell
tfg generate fixtures.yaml --out ./fixtures
exit $LASTEXITCODE
```

Essa última linha é tudo o que falta. É assim que o PowerShell se comporta, e isso não tem a ver
com esta ferramenta, que nos dois casos devolve o código da tabela acima. `cmd`, `bash` e `zsh`
não precisam de nada a mais.

## ❓ Perguntas

### Qual é a diferença para `dd`, `fsutil` ou `truncate`?

Esses comandos dão um arquivo do tamanho certo cheio de nada. Um arquivo de 2 MB chamado
`photo.png` feito assim não é um PNG, então qualquer coisa que realmente o interprete o recusa
pelo motivo errado - e o seu teste também passa pelo motivo errado. Aqui ele é um PNG real de
exatamente 2 MB que abre em um visualizador de imagens, e vem com uma declaração de como o seu
sistema deve tratá-lo.

### É gratuito? Posso usar no trabalho?

Sim para os dois. É GPL-3.0 e não custa nada.

### Posso usar os arquivos gerados em um produto de código fechado?

Sim. A licença cobre o código da ferramenta, não o que ela produz. Arquivos, receitas e manifestos
gerados são saída e não obras derivadas, então você pode versioná-los e distribuí-los sem nenhuma
obrigação.

### Os arquivos contêm dados pessoais reais?

Não. Tudo dentro deles é sintetizado a partir de um seed. Nenhum conjunto de dados é lido, nenhum
serviço é contatado e nenhum conteúdo de terceiros é embutido.

### Vou obter os mesmos arquivos em outra máquina?

Sim, byte a byte, com a mesma receita e o mesmo seed. O projeto testa isso a cada mudança, e
quebrá-lo exige uma versão maior.

### Precisa de internet?

Nunca. Não há telemetria, verificação de atualizações nem cliente de nuvem, e o binário da linha
de comando nem sequer tem uma pilha de rede compilada nele.

A janela tem dois links, Doar e GitHub, e clicar em um deles entrega o endereço ao seu navegador.
É o navegador que faz essa conexão, se você pedir. O programa nunca abre nenhuma.

Se você conectar um assistente de IA a ele, o aplicativo desse assistente normalmente funciona
pela internet, e o que o `tfg mcp` responde vai para a sua conversa. Isso fica desligado até você
permitir.

### Por que uma execução sobre milhares de arquivos é mais lenta no Windows?

Porque o Windows cobra mais por cada caminho que examina, e um comando que percorre milhares de
arquivos examina milhares de caminhos.

Medido na mesma máquina, com 3000 arquivos de 1 kB: `verify` leva cerca de 0,9 segundo no Windows
e cerca de 0,2 segundo no Linux em um contêiner. A profundidade da sua pasta de saída muda o
número do Windows - os mesmos 3000 arquivos são conferidos em mais ou menos metade disso a partir
de um caminho curto como `C:\fixtures`, porque cada pasta acima deles faz parte do que é
examinado.

Se um antivírus vigia a pasta em que você gera, excluir essa pasta também ajuda. Os arquivos que
esta ferramenta grava são inventados a partir de um seed e não contêm nada a ser encontrado.

### E se eu pedir algo impossível?

Você recebe um erro que diz o motivo, com uma sugestão, e nenhum arquivo. O silêncio e o
arredondamento em silêncio são as duas coisas que esta ferramenta não faz.

### Posso gerar um arquivo quebrado de propósito?

Sim. Acrescente `--damage zero-head` e o arquivo sai com exatamente o tamanho pedido e com os
primeiros bytes sobrescritos por zeros. A maioria dos leitores o recusa, e na maioria dos formatos
o manifesto diz que o seu sistema deve rejeitá-lo. `--damage truncate` corta o final e
`--damage append-junk` grava bytes depois dele, sempre no tamanho pedido, e o manifesto diz onde
um corte caiu. Outros cinco quebram uma parte de um PDF. [`tfg damage`](#tfg-damage) lista o que
esta versão sabe fazer, o que cada dano aceita e onde o resultado depende do seu sistema.

```
tfg generate --format png --size 2mb --damage zero-head --out ./zero-head
```

### Quais formatos vêm a seguir?

`7z` e `mp3`.

## 🚧 Em que pé está

Um escopo honesto, porque uma ferramenta que promete demais faz você perder a tarde.

**Funciona de ponta a ponta:** todos os formatos, presets, danos e ferramentas acima, as receitas,
a janela de desktop, `generate`, `validate`, `verify`, `cleanup`, os conjuntos em torno de um
limite, o conteúdo dos arquivos compactados, as faixas de tamanho, as configurações de cada
formato, os manifestos e todos os códigos de saída acima.

**Ainda não está lá:** os formatos `7z` e `mp3`, e as chaves de receita listadas em [Ainda não
disponível](#ainda-não-disponível). Os downloads de Linux não são assinados.

Encontrou um problema ou quer um formato? O [registro de
issues](https://github.com/donislawdev/TestingFilesGenerator/issues) está aberto, e a conversa
sobre o que será feito a seguir também.

Quer ajudar? O [CONTRIBUTING.md](CONTRIBUTING.md) (em inglês) diz o que uma mudança precisa
cumprir para poder entrar, e como traduzir a janela para outro idioma sem escrever nada em Go.

## 🔒 Tudo dentro de um arquivo gerado é inventado

O conteúdo é sintetizado a partir de um seed. Nomes, endereços, e-mails, endereços IP, datas e
horas, números de fatura, linhas de log e todos os outros valores são produzidos por um algoritmo
e não descrevem ninguém. Nenhuma pessoa, empresa, conta ou sistema real é representado, e qualquer
semelhança com um real é coincidência.

Também não se copia nada de lugar nenhum. A ferramenta não lê nenhum conjunto de dados, não
contata nenhum serviço e não embute conteúdo de terceiros - o vocabulário que ela usa é uma lista
curta de palavras comuns do inglês escrita para este projeto. É também por isso que é seguro
versionar o resultado: uma fixture gerada aqui não leva dados pessoais, então não transforma o seu
repositório em algo sobre o qual uma lei de privacidade tenha algo a dizer.

Duas coisas isto não promete. Um valor gerado pode coincidir com um real por acaso, como qualquer
texto aleatório, então trate um endereço de e-mail gerado como inutilizável, e não como livre -
não envie nada para ele. E os arquivos são feitos para exercitar programas, não para parecer
convincentes a um leitor, então não substituem dados de produção anonimizados quando o que você
precisa são distribuições realistas.

## 📄 Licença

Copyright (C) 2026 DonislawDev. O projeto é desenvolvido com um fluxo de trabalho assistido por
IA.

Distribuído sob a Licença Pública Geral GNU, versão 3. O texto completo está em
[LICENSE](LICENSE). Execute `tfg license` para ver a versão curta, com o que ela significa para os
arquivos que você gera.

O binário inclui código compilado de outros projetos. As licenças e os avisos de copyright deles
estão em [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).

**Os arquivos que você gera são seus.** Usar esta ferramenta não coloca o seu projeto sob a GPL.

---

Se isto poupar uma tarde sua, uma estrela ajuda outras pessoas que testam software a encontrá-lo -
e você pode [apoiar o projeto](https://donislawdev.com/support/).
