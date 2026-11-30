<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/svg/logo-on-dark.svg">
    <img src="assets/svg/logo-on-light.svg" alt="loom" width="360">
  </picture>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/runs%20on-llama.cpp-8A63D2" alt="llama.cpp">
  <img src="https://img.shields.io/badge/models-GGUF-2EA44F" alt="Format">
  <img src="https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey" alt="Platform">
  <img src="https://img.shields.io/aur/version/loom-cli-git?logo=archlinux&logoColor=white" alt="AUR">
  <img src="https://img.shields.io/badge/TUI-Bubble%20Tea-FF5F87" alt="TUI">
</p>

Find, download and run local LLMs with [llama.cpp](https://github.com/ggml-org/llama.cpp)

<p align="center">
  <img src="assets/demo.gif" alt="loom demo: launching a model from Library, watching it start in Activity, and picking a quant in Discover">
</p>

## Install

loom expects to have [llama.cpp](https://github.com/ggml-org/llama.cpp#quick-start) already installed

llama-cpp can run on the CPU but for better perforemance loading a model into your GPU is the way to go

llama-

> to run models on the GPU install the llama-cpp build for your GPU
Vulkan runs on most GPUs, CUDA is NVIDIA specific, ROCm is AMD specific, macOS uses Metal.

**Arch Linux**:
```sh
paru -S loom-cli-git ggml-vulkan
# for better performance try to replace `ggml-vulkan` with `ggml-cuda`, `ggml-hip` .. etc
```

**From source**:
```sh
# clone and cd into this repo
go install .
```

> Not on Arch? loom isn't packaged anywhere else yet, see [Contributing](#contributing).

## Usage

Run `loom` to open the interface. Press `?` in any view for keybinds cheatsheet.

<table>
  <tr>
    <td width="50%">
      <img src="assets/screenshots/library.png" alt="Library view: downloaded models with GPU fit, and a download in progress">
      <p><b>Library</b>: where your models and downloads live</p>
    </td>
    <td width="50%">
      <img src="assets/screenshots/discover.png" alt="Discover view: GGUF models sorted by downloads">
      <p><b>Discover</b>: to search, filter and sort GGUF models</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="assets/screenshots/download.png" alt="Quant picker: each quant's size, GPU fit and notes">
      <p><b>Download</b>: pick a quant that fits</p>
    </td>
    <td width="50%">
      <img src="assets/screenshots/run.png" alt="Activity view: a running server and its log">
      <p><b>Activity</b>: currently running models</p>
    </td>
  </tr>
</table>

Everything also works from the CLI:

```sh
loom                                # open the interface
loom run phi4                       # start a model
loom run qwen3-8b --profile fast    # start a model with a profile
loom pull owner/repo                # download a model from Hugging Face
loom ls                             # list downloaded models
loom rm phi4                        # delete a model
loom help run                       # options of a command
```

### Profiles

Opening a model from Library shows the launch sheet: loom remembers every setting you last ran each model with

You may save a models settings as a **profile** for that model, A model can
have as many profiles as you like, such as one for long context and one that runs fast.

The Profiles view lists them all, where you can manage them.


### Gated models

Some models on Hugging Face need you to accept their terms first.
loom marks them `GATED`. To download one:

- accept the terms on the model's page
- give loom a [read token](https://huggingface.co/settings/tokens) in any of these ways:
    - run `hf auth login`
    - paste it into "Hugging Face token" in Config
    - set `$LOOM_HF_TOKEN`

Doctor shows whether a token is set.

## Configuration

Settings live in the Config view. Key bindings can be changed too: `loom keys` prints them in the format to save.

| Variable           | What it does                                                                              |
| ------------------ | ----------------------------------------------------------------------------------------- |
| `LOOM_LLAMA`       | Folder that holds `llama-server` and `llama-cli`, instead of finding them on `$PATH`      |
| `LOOM_MODELS`      | Models folder, instead of the default below                                               |
| `LOOM_HF_TOKEN`    | Hugging Face token for gated models, instead of the one in Config or from `hf auth login` |
| `VISUAL`, `EDITOR` | Linux only: editor that `E` opens, when Config doesn't set one                            |

| OS            | Config, profiles, key bindings       | Models                                      |
| ------------- | ------------------------------------ | ------------------------------------------- |
| Linux and BSD | `$XDG_CONFIG_HOME/loom`              | `$XDG_DATA_HOME/loom/models`                |
| macOS         | `~/Library/Application Support/loom` | `~/Library/Application Support/loom/models` |
| Windows       | `%AppData%\loom`                     | `%LocalAppData%\loom\models`                |

> loom is written and tested on Linux. macOS and Windows support is best effort, so reports from those platforms
are especially welcome.

## Contributing

Issues and pull requests are welcome, whether it's a bug, a missing feature, or a model loom gets wrong.

> Packaging help is wanted too. loom is only on the AUR so far, and packages for Homebrew, Nix, Debian, Fedora, Scoop
or anything else would be appreciated. Open an issue if you'd like to maintain one.

## License

[MIT](LICENSE)
