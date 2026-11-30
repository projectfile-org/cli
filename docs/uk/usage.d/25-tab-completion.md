<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT
-->

# Автодоповнення клавішею Tab

`pf-cli completion` виводить скрипт автодоповнення для оболонки, названої
аргументом: `bash`, `zsh`, `fish` або `powershell`. Завантажте його один раз
на сеанс оболонки або з файла запуску вашої оболонки:

```sh
source <(pf-cli completion bash)
source <(pf-cli completion zsh)
source <(pf-cli completion fish)
```

Доповнюються всі команди, підкоманди, прапорці та значення прапорців, зокрема
перелік `--format` у `get`. Виведіть скрипт, щоб переглянути його, або
встановіть його в каталог автодоповнення вашої оболонки:

```console
$ pf-cli completion zsh --help
Generate the autocompletion script for the zsh shell.
...
```
