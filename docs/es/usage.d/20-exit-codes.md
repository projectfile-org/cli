<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT
-->

# Códigos de salida

Cada salida distinta de cero corresponde a una clase de fallo documentada,
de modo que un script puede ramificar según el tipo de fallo en lugar de
tratar todo valor distinto de cero como «roto». Una orden que tuvo éxito
termina con `0`; cualquier otro valor significa que el trabajo no se completó.

| Código | Significado | Ejemplos |
| --- | --- | --- |
| `1` | Fallo en tiempo de ejecución: no se pudo leer el documento, no se pudo resolver una inclusión o se rechazó una escritura | `pf-cli get --file /nope.yaml identity.name`, una inclusión inalcanzable, una escritura fallida |
| `2` | Error de uso: la invocación en sí es incorrecta y no se ejecutó nada | `pf-cli --nope`, `pf-cli bogus`, `pf-cli set` sin ruta |
| `3` | El campo solicitado no existe | `pf-cli get identity.bogus`, `pf-cli get identity.name --exists` sobre un campo ausente |
| `4` | La validación falló: el documento se leyó y no cumple el esquema v1 | `pf-cli validate` sobre un documento al que le faltan campos obligatorios |

```console
$ pf-cli get identity.bogus; echo $?
identity.bogus: no such field. To continue, list what is there with pf-cli get identity --format yaml, or pass --default <value> to fall back.
3
$ pf-cli bogus; echo $?
Error: unknown command "bogus" for "pf-cli". Run pf-cli --help to see every command.
2
```

Los códigos `2`, `3` y `4` eran todos `1` antes de que existiera este mapa.
Un llamador que distingue solo entre «distinto de cero» y «cero» no se ve
afectado; uno que ramificaba únicamente según `1` ahora ve `3` para un campo
ausente y `4` para un fallo de esquema.
