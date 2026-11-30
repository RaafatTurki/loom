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

Find, download and run local LLMs with [llama.cpp](https://github.com/ggml-org/llama.cpp), from a terminal
interface that explains every flag it passes.

<table>
  <tr>
    <td width="50%">
      <img src="assets/screenshots/library.png" alt="Library view: downloaded models with GPU fit, and a download in progress">
      <p><b>List</b> your models and downloads in one place.</p>
    </td>
    <td width="50%">
      <img src="assets/screenshots/discover.png" alt="Discover view: GGUF models sorted by downloads">
      <p><b>Discover</b> models from the Hugging Face</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="assets/screenshots/download.png" alt="Quant picker: each quant's size, GPU fit and notes">
      <p><b>Download</b> the quant that fits</p>
    </td>
    <td width="50%">
      <img src="assets/screenshots/run.png" alt="Activity view: a running server and its log">
      <p><b>Run</b> it</p>
    </td>
  </tr>
</table>

## Install

loom runs models with [llama.cpp](https://github.com/ggml-org/llama.cpp#quick-start), and any build of it works. It
runs on the CPU out of the box. For a GPU, pick a build for it: Vulkan runs on most GPUs, CUDA and ROCm are made for
NVIDIA and AMD, and macOS uses Metal.

On Arch Linux, from the [AUR](https://aur.archlinux.org/packages/loom-cli-git). It pulls in llama.cpp; add a GPU
backend such as `ggml-vulkan` (`paru -Ss ggml` lists them all):

```sh
paru -S loom-cli-git ggml-vulkan
```

From source, once llama.cpp is installed:

```sh
go install .
```

## Use

```
loom                   open the interface
loom run phi4          start a model, explaining each flag
loom pull owner/repo   download from Hugging Face
loom ls                list downloaded models
loom rm phi4           delete a model
loom help run          options of a command
```

## Gated Models

Some models on Hugging Face are gated: you have to accept their terms before you can download them.
loom marks them `GATED` in Discover and Library. To download one:

1. Open the model's page on [huggingface.co](https://huggingface.co) and accept its terms.
2. Create a [read token](https://huggingface.co/settings/tokens). For a fine-grained token, allow it to read public gated repos.
3. Give loom the token in one of three ways:
   - Run `hf auth login`. loom finds the token it saves in `~/.cache/huggingface` (or `$XDG_CACHE_HOME/huggingface`).
   - Paste it into "Hugging Face token" in Config. It's saved to `creds.json` in loom's config folder, readable only by you.
   - Set `$LOOM_HF_TOKEN`. This overrides the other two, and Config overrides `hf auth login`.

Doctor shows whether loom found a token. Without one, gated downloads are refused and public models still work.


## Environment

| Variable           | What it does                                                                              |
| ------------------ | ----------------------------------------------------------------------------------------- |
| `LOOM_LLAMA`       | Folder that holds `llama-server` and `llama-cli`, instead of finding them on `$PATH`      |
| `LOOM_MODELS`      | Models folder, instead of `loom/models` in the data folder (see below)                    |
| `LOOM_HF_TOKEN`    | Hugging Face token for gated models, instead of the one in Config or from `hf auth login` |
| `VISUAL`, `EDITOR` | Linux only: editor that `E` opens, when Config doesn't set one                            |


## Dirs

| OS            | Config, profiles, key bindings       | Models                                      |
| ------------- | ------------------------------------ | ------------------------------------------- |
| Linux and BSD | `$XDG_CONFIG_HOME/loom`              | `$XDG_DATA_HOME/loom/models`                |
| macOS         | `~/Library/Application Support/loom` | `~/Library/Application Support/loom/models` |
| Windows       | `%AppData%\loom`                     | `%LocalAppData%\loom\models`                |


## Cross Platform

Loom was written and tested on Linux.
Mac and Windows support was implemented as best effort.
