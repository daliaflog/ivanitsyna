# Проверка Docker Compose

[Полный запуск GitHub Actions с архивом compose-log](https://github.com/daliaflog/ivanitsyna/actions/runs/49951477441) на коммите e786966.

Выдержка из вывода команды в Linux

```text
$ make integration-tests
tests-1     | === RUN   TestCalendar
calendar-sender-1  | {"time":"2026-12-17T01:33:40.228806793Z","level":"INFO","msg":"notification","event":"1797471818000000000","title":"test","user":"1797471818000000000","start":"2026-12-17T01:43:38Z"}
tests-1            | --- PASS: TestCalendar (1.53s)
tests-1            | PASS
tests-1 exited with code 0
calendar-sender-1 exited with code 0
calendar-1 exited with code 0
calendar-scheduler-1 exited with code 0
db-1 exited with code 0
rabbit-1 exited with code 0
 Network otus-calendar-test_default Removed
```
