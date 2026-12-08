# ble2homed → homed-ble (план Б): план доработки (2026-12-08)
Источник: github.com/avaksru/ble2homed, коммит 21f1b98 (2026-12-07), клон /tmp/ble2homed-b (только чтение). Требования: memory/homed-ble-plan-b.md + homed-ble-research.md.

## 1. Что такое ble2homed
- **Go 1.22**, а не Qt/C++ (≈8.1k строк). Зависимости: tinygo.org/x/bluetooth v0.10 (BlueZ/D-Bus на Linux), paho.mqtt, zerolog, yaml.v3.
- **Источник BLE: только локальный адаптер хоста** (`internal/ble/scanner.go`: циклы scan_interval/restart_pause, watchdog, сброс через hciconfig/bluetoothctl, шардированный дедуп). Сетевых прокси (ESPHome/adv2eth) нет.
- Парсеры (`internal/parser`): BTHome v2 FCD2 (**без шифрования**: encrypted пропускается), Xiaomi MiBeacon FE95 (**с AES-CCM bindkey**, crypto/aes), ATC/PVVX 181A, iBeacon, Eddystone, iTAG (присутствие), весы (weight/body), «HA JSON» в имени. Нет Ruuvi, Govee, Qingping.
- MQTT/HOMEd: `service/ble` (LWT), `status/ble`, `device/ble/<id>`, `expose/ble/<id>`, `fd/ble/<id>[/<sensor>]`, `command/ble`: togglePermitJoin, removeDevice, updateDevice, getProperties; события `event/ble`. permitJoin + database.json, presence_timeout, история средних (history), HA discovery (`internal/discovery`).
- Веб: свой мини-HTTP (`internal/web`, порт 8081, JSON-статус) + **плагин для homed-web** `homed-web/plugin/{js/ble.js, html/ble/*}` (список, правка, удаление, info) — ставится install.sh поверх homed-web, не upstream.
- Конфиг JSON/YAML (`configs/homed-ble.conf`), не INI как у homed-*.
- Сборка/CI: `build-multi-arch.yml` — кросс-сборка linux amd64/armv7/arm64/riscv64/mips/mips64/ppc64le/s390x (артефакты почему-то названы `picoclaw-*`), **go test в CI не запускается**; в репо закоммичены бинарники (`cmd/ble2homed/homed-ble`, `.exe`). Тесты: 28 юнит-тестов (BTHome 16, весы, Xiaomi, iTAG, publisher, types). GATT/connect нет (BLEConfig.Connect=false, кода нет).
- Добавление устройства: новый `parse*` в parser.go/отдельном файле + ветка в `ParseBLEDataWithBindKey` по UUID + маппинг ключей в expose; JSON-библиотеки моделей нет.

## 2. Gap-анализ (требования плана Б ↔ ble2homed)
| Требование | В ble2homed | Статус |
|---|---|---|
| Сервис HOMEd `ble`, status/service/LWT | есть | ✅ |
| device/expose/fd, command/ble, event/ble | есть (td — только ответы на команды) | ✅/≈ |
| HA discovery | есть | ✅ |
| permitJoin, database, remove/rename | есть | ✅ |
| Web-UI в homed-web | плагин ble.js (вне upstream) | ≈ (нужен upstream-PR или договор) |
| Конфиг INI `/etc/homed/homed-ble.conf` как у homed-* | JSON/YAML | ≈ (не критично) |
| Источник: локальный HCI | есть | ✅ (бонус) |
| **ESPHome native API клиент (TCP 6053, framing, Hello/DeviceInfo/Ping, реконнект)** | нет | ❌ |
| **Noise NNpsk0 (encryption.key)** | нет | ❌ |
| Подписка raw adv (66→93), batch, ScannerSetMode active/passive | нет | ❌ |
| Несколько прокси, лучший RSSI, `proxy` в device | нет (один адаптер) | ❌ |
| mDNS `_esphomelib._tcp` | нет | ❌ (опц.) |
| BTHome v2 encrypted (AES-CCM bindkey) | нет | ❌ |
| Xiaomi MiBeacon + bindkey | есть | ✅ |
| ATC/PVVX custom | есть (181A) | ✅ проверить pvvx-формат 15/17 байт |
| Ruuvi, Govee, Qingping | нет | ❌ |
| JSON-библиотека моделей | нет | ❌ (опц.) |
| GATT через прокси (68–86, слоты 80/81) | нет | ❌ (опц., Э6) |
| adv2eth (план А) | нет | — (отклонён; дешёвый бонус через тот же интерфейс Source) |
| CI с тестами, пакеты deb/ipk/apk | только бинарники, без go test | ≈ |

**Главный вывод**: брать ble2homed как базу и делать план Б **на Go** выгоднее, чем новый Qt-сервис: MQTT/HOMEd-слой, БД, discovery, UI-плагин, парсеры уже есть (≈ Э1+половина Э4+Э7 плана Б). Отпадают крупнейшие риски плана Б: Noise/X25519/ChaCha в Go есть готовые (`golang.org/x/crypto/{curve25519,chacha20poly1305}`, `github.com/flynn/noise` поддерживает NNpsk0), нет ограничений exceptions/RTTI, big-endian MIPS — `encoding/binary`, Go кросс-компилирует под mips/mipsle без Docker+Qt. Минус: это не «родной» Qt-сервис u236 (upstream-принятие в homed не светит, это сторонний сервис avaksru).

## 3. Готовое из open-source (проверить лицензию/активность перед взятием)
- ESPHome API на Go: `github.com/mycontroller-org/esphome_api` (protobuf+Noise, клиент) — **не проверено**, поддерживает ли 93/raw adv; иначе генерировать `api.proto` через `protoc-gen-go` (google.golang.org/protobuf) из esphome/esphome (proto-файл = описание протокола).
- Noise: `github.com/flynn/noise` (BSD-3), паттерн NNpsk0 + prologue `NoiseAPIInit\0\0`.
- mDNS: `github.com/hashicorp/mdns` или `github.com/grandcat/zeroconf` (MIT).
- Эталон поведения: Python `aioesphomeapi` (handshake, порядок сообщений), `bleak-esphome` для GATT.
- Декодеры Ruuvi/Govee/Qingping/BTHome-encrypted: портировать логику из `Bluetooth-Devices/*-ble` (Python, MIT) и `theengs/decoder` (GPLv3 — только как справку, если лицензия ble2homed не GPL; у ble2homed лицензия в README — уточнить).

## 4. Поэтапный план (1 разработчик, знает Go)
- **Э0 Подготовка (0.5д)**: форк/ветка, сборка+`go test ./...` локально (Go ставится в ~/.local без sudo), тестовый ESP32 BT proxy (plaintext и с ключом) + mosquitto + homed-web в docker; связаться с avaksru (принимает ли PR, планы). Приёмка: текущий ble2homed работает с локальным HCI.
- **Э1 Рефакторинг источника (1д)**: интерфейс `Source` (Start/Stop, chan `types.Advertisement`{MAC, RSSI, addrType, raw AD, sourceID}); `ble.Scanner` → `LocalSource`; общий AD-разборщик raw→ServiceData/ManufacturerData/Name (у ESPHome приходит сырой AD ≤62 байт, а парсеры сейчас берут поля tinygo). Конфиг `sources: [{type: local}|{type: esphome, host, port, key, name}]`, совместимость со старым `ble:`. Приёмка: всё как раньше, юнит-тест AD-разбора. Зависит от Э0.
- **Э2 ESPHome API plaintext (1.5д)**: `internal/esphome`: framing (0x00,varint,varint), protobuf (сгенерированный или из библиотеки), Hello/DeviceInfo(feature flags)/Ping/Disconnect, Subscribe(66, raw flag)→93, ScannerSetMode, keepalive, реконнект с backoff, лимит кадра 64 КБ. Приёмка: поток реклам с ESP32, датчики видны в homed-web. Зависит от Э1.
- **Э3 Noise NNpsk0 (1д)**: flynn/noise, framing 0x01+u16 BE, server hello (name+mac), понятная ошибка на неверный ключ. Приёмка: коннект к прокси с `encryption.key`; тест на записанном handshake/векторе. Зависит от Э2.
- **Э4 Несколько прокси (1д)**: N источников, дедуп по MAC+payload, выбор лучшего RSSI, поля `rssi`, `proxy` в fd/device, статус прокси в `status/ble` (online/offline, версия ESPHome, flags). Зависит от Э2.
- **Э5 Декодеры (2–2.5д)**: BTHome v2 encrypted (AES-CCM, bindkey из updateDevice — механизм как у Xiaomi), Ruuvi RAWv2 (0x0499), Govee (H5074/H5075/H5179…), Qingping (FDCD), проверка pvvx custom 15/17 байт. Тесты на реальных пакетах. Независим, можно параллельно с Э2–Э4.
- **Э6 Упаковка/CI (1д)**: `go test` в CI, убрать бинарники из git, systemd/procd юниты, сборка mipsle (сейчас только mips/mips64 — добавить mipsle, arm v6/v5 для OpenWrt), deb/ipk по желанию, README про ESPHome. Независим.
- **Э7 mDNS-обнаружение (0.5–1д, опц.)**: zeroconf `_esphomelib._tcp`, `sources: auto`, ключи по имени устройства. Зависит от Э2.
- **Э8 UI (1д)**: в плагине ble.js — колонка proxy/RSSI, поле bindkey для BTHome, страница прокси (статус). Зависит от Э4/Э5.
- **Э9 GATT через прокси (4–5д, опц., по запросу)**: 68 connect v3, 70–72 services, read/write/notify, слоты 80/81, очередь, `td/ble/<id>` → write; 1–2 драйвера (LYWSD03MMC настройки/время). Зависит от Э4.
Итого ядро (Э0–Э6): ≈8–8.5 дн. (против ≈11 у Qt-плана Б), +UI/mDNS ≈2, +GATT ≈4–5.

## 5. Риски
1. Upstream: проект одного автора (avaksru), активный (коммит 2026-12-07); PR могут не принять или код быстро разойдётся → держать изменения маленькими PR, при отказе — форк.
2. Совместимость с HA на одном прокси: несколько API-клиентов, общий scanner mode/GATT-слоты (active/passive конфликт) — **проверить на железе в Э2**.
3. Эволюция ESPHome API (67 удалён, пароли удалены, Capabilities ≥1.15): поддерживать только 93, логировать api_version, тест на 2 версиях ESPHome.
4. Парсеры сейчас завязаны на структуры tinygo (ServiceData по UUID-строке, `strings.Contains`) — рефакторинг Э1 может сломать текущее поведение; нужны тесты-«снимки» до рефакторинга.
5. Лицензия ble2homed не проверена (в README раздел есть, текст не прочитан) — уточнить перед копированием чужих декодеров.
6. Размер бинарника Go (~8–12 МБ) на OpenWrt-роутерах с 16 МБ флеш — `-ldflags="-s -w"`, upx опционально.
7. Не проверено: поддержка raw adv в mycontroller-org/esphome_api; формат 181A pvvx в текущем parseATC.

## 6. Порядок PR (все от master upstream, не стековые; Conventional Commits)
1. `ci: run go test, drop committed binaries, fix artifact names` (Э6, часть) — дёшево, разогрев отношений с автором.
2. `test: snapshot tests for parsers` (страховка перед рефакторингом).
3. `refactor: Source interface and raw AD parser` (Э1).
4. `feat: ESPHome Bluetooth proxy source (plaintext)` (Э2).
5. `feat: Noise encryption for ESPHome API` (Э3).
6. `feat: multiple proxies, best RSSI, proxy status` (Э4).
7. `feat: BTHome encrypted`, затем отдельные `feat: Ruuvi`, `feat: Govee`, `feat: Qingping` (Э5, параллельно с 4–6).
8. `feat(web): proxy column and bindkey in ble.js` (Э8), `feat: mDNS discovery` (Э7).
9. `feat: GATT via ESPHome proxy` (Э9, только по запросу).
