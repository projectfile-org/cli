<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT
-->

# Autocompletado con tabulador

`pf-cli completion` imprime el script de autocompletado del intérprete de
órdenes indicado como argumento: `bash`, `zsh`, `fish` o `powershell`.
Cárguelo una vez por sesión del intérprete o desde el archivo de inicio de
su intérprete:

```sh
source <(pf-cli completion bash)
source <(pf-cli completion zsh)
source <(pf-cli completion fish)
```

Se completan todas las órdenes, subórdenes, opciones y valores de opciones,
incluida la lista de `--format` en `get`. Imprima el script para inspeccionarlo
o instálelo en el directorio de autocompletado de su intérprete:

```console
$ pf-cli completion zsh --help
Generate the autocompletion script for the zsh shell.
...
```
