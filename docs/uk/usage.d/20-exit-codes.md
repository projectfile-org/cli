<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT
-->

# Коди завершення

Кожне ненульове завершення відповідає одному задокументованому класу збою,
тож скрипт може розгалужуватися за видом збою, а не вважати кожне ненульове
значення «зламаним». Команда, що виконалася успішно, завершується з кодом
`0`; будь-яке інше значення означає, що роботу не завершено.

| Код | Значення | Приклади |
| --- | --- | --- |
| `1` | Збій під час виконання: документ не вдалося прочитати, не вдалося розв’язати включення або запис відхилено | `pf-cli get --file /nope.yaml identity.name`, недоступне включення, невдалий запис |
| `2` | Помилка використання: сам виклик неправильний, і нічого не виконувалося | `pf-cli --nope`, `pf-cli bogus`, `pf-cli set` без шляху |
| `3` | Запитуваного поля немає | `pf-cli get identity.bogus`, `pf-cli get identity.name --exists` для відсутнього поля |
| `4` | Перевірка не пройшла: документ прочитано, і він порушує схему v1 | `pf-cli validate` для документа без обов’язкових полів |

```console
$ pf-cli get identity.bogus; echo $?
identity.bogus: no such field. To continue, list what is there with pf-cli get identity --format yaml, or pass --default <value> to fall back.
3
$ pf-cli bogus; echo $?
Error: unknown command "bogus" for "pf-cli". Run pf-cli --help to see every command.
2
```

Коди `2`, `3` і `4` раніше всі були `1`, доки не з’явилася ця таблиця. Виклик,
що розрізняє лише «ненульове» та «нуль», це не зачіпає; той, що розгалужувався
лише за `1`, тепер бачить `3` для відсутнього поля та `4` для збою схеми.
