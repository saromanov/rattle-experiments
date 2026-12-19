# rattle-router

Экспериментальный роутер и HTTP/1.1-сервер на Rattle. Цель — проверить, что
роутер, написанный на Rattle, может конкурировать с Go/Rust-решениями
(`httprouter`, `chi`, `gin`, `fiber`, `axum`, `matchit`, `actix-web`) по
HTTP-пропускной способности и по скорости матчинга маршрутов.

В репозитории три части:

- `rattle/src/router.rt` — ядро роутера: сегментный trie, матчинг без аллокаций.
- `rattle/src/main.rt` — HTTP/1.1-сервер с 48 маршрутами приложения и
  бенчмарк-режимом `--route-bench N`.
- `bench/` — серверы-конкуренты на Go/Rust, raw loadgen, микробенчмарки,
  скрипт `bench/run_bench.sh` и результаты замеров.

## Возможности

### Роутер (`router.rt`)

- Сегментный trie со статическими детьми, параметрическими (`:param`) и
  catchall (`*name`) узлами; статические дети хранятся отсортированными, поиск
  бинарный.
- Приоритет веток: static > `:param` > `*catchall`; при неудаче в более
  приоритетной ветке выполняется backtracking к менее приоритетной.
- Методы: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`
  (битовая маска методов на узле).
- До 8 параметров в маршруте (`MAX_PARAMS = 8`), буфер редиректа 256 байт
  (`REDIR_MAX = 256`).
- `match_path(method, path)` не аллоцирует: сегменты и параметры отдаются как
  смещения (`starts`/`ends`) в исходный путь.
- Результат матчинга: `K_MATCHED`, `K_METHOD_NOT_ALLOWED` (с маской `allow`),
  `K_REDIRECT` (новый путь в `redir`), `K_NOT_FOUND`.
- Percent-decoding сегментов (`decode_param`) и разбор query-параметров
  (`query_param`).
- Нормализация пути (`clean_path`): схлопывание `//`, удаление `.` и `..`,
  возврат редиректа, если нормализованный путь отличается от исходного.
- Автоматические редиректы по trailing slash: путь без `/` в конце, для
  которого есть маршрут с `/`, и наоборот. Для `GET`/`HEAD` — 301, для
  остальных методов — 308.
- Валидация при добавлении маршрута: известный метод, шаблон начинается с `/`,
  нет пустых сегментов, `:name` и `*name` непустые, catchall только последний,
  запрет дубликата пары «метод + маршрут».

### HTTP-сервер (`main.rt`)

- HTTP/1.1 и HTTP/1.0, keep-alive и pipelining (несколько запросов на одном
  соединении/в одном чтении), `Connection: close`.
- `Content-Length` и `Transfer-Encoding: chunked` в запросах.
- Автоматическая обработка `HEAD` (как `GET`, но без тела) и `OPTIONS` для
  существующих путей (204 + `Allow`).
- Коды ответов: 200/201/204, 301/308 (редиректы), 400, 404, 405 + `Allow`,
  413 (тело больше 1 МиБ), 417 (`Expect`), 431 (заголовки больше 64 КиБ).
- JSON-экранирование значений параметров (`append_json_escaped`): кавычки,
  обратный слэш, управляющие символы.
- Один `write_all` на ответ, `TCP_NODELAY` на каждом соединении, поток на
  соединение.
- Проверки входных данных: метод/версия/имя заголовка как token, длина
  `Content-Length` и лимит тела, размеры строк chunked, обязательный `Host` для
  HTTP/1.1, корректность `Expect`/`100-continue`, отклонение невалидного
  `Transfer-Encoding` и конфликта `Transfer-Encoding` + `Content-Length`.

Финальные защиты HTTP-сервера:

- строгий `Content-Length`: без переполнения и дублей;
- только `Transfer-Encoding: chunked`, запрет `TE` + `CL`;
- один непустой `Host` для HTTP/1.1;
- запрет CTL и obs-fold в заголовках;
- валидация request-target, метода и версии;
- `Expect: 100-continue` / 417;
- percent-decoding пути с UTF-8-валидацией, `%2F` запрещён;
- нормализация `..` / `//` / `.` с re-encoded `Location`;
- дедлайн запроса 30 с и таймауты сокета;
- лимит 4096 активных соединений;
- лимит заголовков 64 КиБ и тела 1 МиБ;
- сжатие большого буфера ответа;
- ошибки `accept` с паузой, безопасный `spawn` потока на соединение.

## Архитектура и API

```rattle
pub struct Router { nodes: Vec<RNode> }

impl Router {
    pub fn new() -> Router;
    pub fn add(&mut self, method: &str, pattern: &str, handler: i32) -> Result<(), &'static str>;
    pub fn match_path(&self, method: &[u8], path: &[u8]) -> Match;
}
```

`Match`:

- `kind: u8` — `K_NOT_FOUND`, `K_MATCHED`, `K_METHOD_NOT_ALLOWED`, `K_REDIRECT`.
- `handler: i32` — идентификатор обработчика, заданный в `add`.
- `allow: u16` — маска методов (`M_GET`, `M_POST`, `M_PUT`, `M_PATCH`,
  `M_DELETE`, `M_HEAD`, `M_OPTIONS`) для 405/`Allow`.
- `count: u8`, `starts/ends: [usize; MAX_PARAMS]`, `catchall: bool` — параметры
  как диапазоны в пути; последний диапазон для catchall идёт до конца пути.
- `redir_len: usize`, `redir: Redir` — новый путь для редиректа
  (`Redir::Path([u8; REDIR_MAX])`).

Пример добавления маршрута и диспетчеризации по `handler`:

```rattle
mod router;

use router::{Match, Router, K_MATCHED, K_METHOD_NOT_ALLOWED, K_REDIRECT};

fn build_router() -> Router {
    let mut r = Router::new();
    r.add("GET", "/api/v1/users/:id", 1).unwrap();
    r.add("GET", "/api/v1/static/*filepath", 2).unwrap();
    r
}

fn dispatch(handler: i32, path: &[u8], m: &Match) -> (&'static str, &'static str) {
    match handler {
        1 => ("200 OK", "application/json"),
        2 => ("200 OK", "text/plain"),
        _ => ("404 Not Found", "application/json"),
    }
}
```

Логика обработки `Match` в сервере:

- `K_MATCHED`: вызвать `dispatch(m.handler, ...)`, параметр `i` — это
  `&path[m.starts[i]..m.ends[i]]`, при наличии `%` прогнать через
  `decode_param`.
- `K_METHOD_NOT_ALLOWED`: вернуть 405 с `Allow` по битам `m.allow` (или 204 для
  `OPTIONS`).
- `K_REDIRECT`: вернуть 301 для `GET`/`HEAD` и 308 для остальных методов с
  `Location` из `m.redir` (+ исходный query).
- `K_NOT_FOUND`: 404 JSON `{"error":"not found"}`.

## Сборка и запуск

```bash
~/.rattle/bin/rattle-run --release --build-only -o rattle/server.bin rattle
./rattle/server.bin
./rattle/server.bin 127.0.0.1:19090
./rattle/server.bin --route-bench 1000000
```

Без аргументов сервер слушает `127.0.0.1:18080`.

## Тесты

```bash
python3 tests/test_http.py
python3 tests/test_http.py --binary rattle/server.bin --addr 127.0.0.1:18080
```

Скрипт сам запускает бинарь, ждёт `/health`, гоняет интеграционные тесты
(raw socket + `http.client`) и завершает процесс. Тесты покрывают маршруты,
404/405/`Allow`/`OPTIONS`/`HEAD`, keep-alive, pipelining, `Connection: close`,
chunked, редиректы и нормализацию пути, percent-decoding, JSON-экранирование,
`Expect: 100-continue`/417 и проверки невалидных заголовков.

`tests/test_http.py` содержит 40 проверок (все PASS), включая отказ `%2F` с
400, re-encoding `Location` (`%20`/`%3F`), `HEAD` на битых запросах и длинный
путь с `..`.

## Бенчмарки

```bash
ROOT=$PWD bash bench/run_bench.sh
RUNS=1 RUNS16=1 DURATION=1s WARMUP=500ms OUT=/tmp/bench.txt bash bench/run_bench.sh
```

`bench/run_bench.sh` по очереди поднимает 8 серверов на `127.0.0.1:18080`
(сервер на CPU 0-5 с `GOMAXPROCS=6`, loadgen на CPU 6-11), гоняет loadgen с
`c=64` (`RUNS`, по умолчанию 3) и `c=16` (`RUNS16`, по умолчанию 2), пишет в
`$OUT` (по умолчанию `bench/results-http.txt`, файл перезаписывается) строки
loadgen и `cpu_ticks_delta`/`cpu_us_per_req` по `/proc/$PID/stat`.

Микробенчмарк матчинга:

```bash
./rattle/server.bin --route-bench 1000000
./bench/micro/rust/micro-matchit 1000000
./bench/micro/go/micro-go -router httprouter -iterations 1000000
./bench/micro/go/micro-go -router chi -iterations 1000000
./bench/micro/go/micro-go -router stdlib -iterations 1000000
```

### Результаты HTTP (медианы, шумный хост)

| сервер        | c=64 rps | c=64 p99_us | c=64 cpu_us/req | c=16 rps | c=16 p99_us | c=16 cpu_us/req |
|---------------|----------|-------------|-----------------|----------|-------------|-----------------|
| rattle        | 190173   | 1800        | 30.82           | 170309   | 260         | 30.50           |
| go-fiber      | 155269   | 2285        | 39.02           | 134097   | 310         | 41.73           |
| rust-actix    | 139429   | 2465        | 47.61           | 121261   | 338         | 52.64           |
| rust-axum     | 137526   | 1795        | 46.52           | 112615   | 482         | 46.59           |
| go-gin        | 102888   | 3095        | 64.16           | 96672    | 626         | 65.54           |
| go-httprouter | 98304    | 3325        | 66.63           | 95404    | 606         | 66.75           |
| go-chi        | 95955    | 3405        | 67.84           | 90092    | 718         | 67.70           |
| go-stdlib     | 94055    | 3415        | 70.71           | 86909    | 744         | 70.16           |

`errors=0` у всех серверов.

### Микробенчмарк (ns/match)

| роутер      | ns/match     |
|-------------|--------------|
| Rattle      | ~114–128 (медиана 114.9) |
| matchit     | ~145–156 |
| httprouter  | ~288 |
| chi         | ~480 |
| stdlib      | ~900 |

Оговорка: числа получены после всех security-фиксов; хост шумный, результаты
зависят от фоновой нагрузки и частот CPU;
`cpu_us_per_req` — процессорное время сервера (utime+stime из
`/proc/$PID/stat`), делённое на число запросов, оно меньше зависит от шума, чем
rps.

## Вдохновение и соответствия

- `julienschmidt/httprouter` — идея компактного radix/trie, trailing slash
  redirect, clean path, 405 + `Allow`, авто-`OPTIONS`.
- `go-chi/chi` — бенч-аналог по HTTP-слою; composability/middleware/группы не
  реализованы, из chi взята только схема агрегирования `Allow` при 405.
- `tokio-rs/axum` и `ibraheemdev/matchit` — приоритет статических веток,
  backtracking, catchall-параметры.
- `gin-gonic/gin`, `gofiber/fiber`, `actix/actix-web` — бенч-аналоги HTTP
  (каркасы приложений на Go/Rust).

## Ограничения

- Rattle — research preview; сборка `--release` без проверки доказательств
  (unproved build): оптимизация O3 включена, формальных гарантий нет.
- Нет middleware, групп маршрутов, regex-ограничений параметров, именованных
  маршрутов и reverse routing.
- Нет TLS, HTTP/2+, сжатия, пула потоков/event loop (поток на соединение).
- Нет потоковой отдачи тел и backpressure; тело запроса буферизуется целиком.
- HTTP-сервер в `main.rt` — демонстрационный: 48 фиксированных маршрутов,
  фиксированные ответы.
