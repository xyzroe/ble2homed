# ble2homed - BLE to MQTT Bridge

Полноценный BLE для интеграции Bluetooth Low Energy устройств в экосистему HOMEd.

Сканирует эфир, парсит рекламные пакеты и публикует все данные в MQTT по стандарту HOMEd.


## ✅ Основные возможности

- Фоновое сканирование BLE устройств (непрерывно или циклами)
- Полная совместимость с протоколом HOMEd
- Автоматическое обнаружение устройств в веб интерфейсе HOMEd
- Парсинг рекламных данных без подключения
- Отдельные топики для каждого сенсора (совместимо с recorder)
- Опциональный веб интерфейс для мониторинга
- Поддержка конфигурации в форматах YAML и JSON
- Низкое потребление ресурсов

## 🚀 Installation

Every build contains the `homed-ble` binary, the default configuration
`homed-ble.conf` and the homed-web plugin. All variants install the same files:

| Path | Contents |
|---|---|
| `/usr/bin/homed-ble` | the service binary |
| `/etc/homed/homed-ble.conf` | configuration (JSON or YAML); kept on update and remove |
| `/usr/share/homed-web/plugin/` | homed-web plugin (`js/ble.js`, `html/ble/`) |
| `/etc/init.d/homed-ble` (OpenWrt) or `homed-ble.service` (systemd) | the service, enabled and started |
| `/opt/homed-ble/database.json` | device database (`database_path`), created at runtime |

The plugin needs homed-web with plugin support (it loads `plugin/js`); it was
checked with homed-web 2.25.2, homed-web 2.9.4 has no plugin support. Reload the
web page after installing. Without homed-web the plugin files do no harm.

### Releases and nightly builds

- [Releases](https://github.com/avaksru/ble2homed/releases): tagged versions `v*`.
- [`nightly`](https://github.com/avaksru/ble2homed/releases/tag/nightly): a
  pre-release rebuilt from every commit to `main` (the `nightly` tag is moved to
  that commit). Its notes list the commit, date, version (`homed-ble -version`
  prints `nightly-<date>-<commit>`) and the binary sizes. It may be unstable.

Assets of a release:

- `ble2homed-linux-<arch>.tar.gz` for amd64, arm64, armv7, mips, mipsle (both
  softfloat), mips64, riscv64, ppc64le, s390x: `homed-ble`, `homed-ble.conf`,
  `homed-web/`;
- `homed-ble_<version>_<arch>.ipk` for OpenWrt up to 24.10 (opkg);
- `homed-ble_<version>_<arch>.apk` for OpenWrt 25.12+ (apk);
- `homed-ble_<version>_<arch>.deb` for Debian/Ubuntu (amd64, arm64, armhf);
- `SHA256SUMS`: `sha256sum -c SHA256SUMS --ignore-missing`.

### OpenWrt (.ipk)

Find your package architecture with `opkg print-architecture` (the line with the
highest priority, e.g. `arm_cortex-a7_neon-vfpv4`), download the matching `.ipk`
and install it:

```sh
opkg install /tmp/homed-ble_*_arm_cortex-a7_neon-vfpv4.ipk
logread -e homed-ble            # log
/etc/init.d/homed-ble restart   # after editing /etc/homed/homed-ble.conf
opkg remove homed-ble           # an edited configuration is kept
```

Packages are built for x86_64, aarch64 (`generic`, `cortex-a53/a72/a76`), ARMv7
with VFP (`arm_cortex-a5/a7/a8/a9/a15`), `mips_24kc`, `mips_mips32`,
`mipsel_24kc`, `mipsel_74kc` and `mipsel_mips32`. They are built in CI without the
OpenWrt SDK (`tools/mkpkg`) and work with opkg (OpenWrt up to 24.10; for OpenWrt
25.12+ see below). For other targets use `install.sh` or the archive. An update
keeps an edited `/etc/homed/homed-ble.conf` and puts the new default next to it as
`homed-ble.conf-opkg`.

### OpenWrt 25.12+ (.apk)

OpenWrt 25.12 replaced opkg with apk (apk-tools v3). Download the `.apk` for the
architecture in `/etc/apk/arch` (same names as for the `.ipk`) and install it. The
packages are not signed with an OpenWrt key, so apk needs `--allow-untrusted`
(check the file against `SHA256SUMS` instead):

```sh
cat /etc/apk/arch
apk add --allow-untrusted /tmp/homed-ble_*_aarch64_cortex-a53.apk
logread -e homed-ble
apk del homed-ble               # an edited configuration is kept
```

The same architectures as for the `.ipk` are built; versions follow apk rules
(nightly `2.0.0_git202612091530` instead of `2.0.0+nightly202612091530.abc1234`).
An update keeps an edited `/etc/homed/homed-ble.conf` and puts the new default
next to it as `homed-ble.conf.apk-new`. The packages are built in CI with
`apk mkpkg` from Alpine's static apk-tools (`APK=/path/to/apk.static
scripts/package.sh ...`).

### Debian / Ubuntu (.deb)

```sh
sudo apt install ./homed-ble_*_arm64.deb
journalctl -u homed-ble -f
sudo apt remove homed-ble       # keeps the configuration; purge removes it
```

### install.sh (any Linux with systemd, or OpenWrt)

```sh
# latest release (falls back to nightly when the repository has no release)
curl -fsSL https://raw.githubusercontent.com/avaksru/ble2homed/master/install.sh | sh
# nightly build or a given release; on systemd hosts run it with sudo
curl -fsSL https://raw.githubusercontent.com/avaksru/ble2homed/master/install.sh | sudo sh -s -- --version nightly
# remove (the configuration is kept unless --purge is given)
sh install.sh uninstall
```

Options (or environment variables): `--repo OWNER/NAME` (`REPO`, default
`avaksru/ble2homed`, e.g. a fork), `--version latest|nightly|<tag>` (`VERSION`),
`--no-start`, `--purge`, `--force`. The script picks the archive for the machine
(`uname -m`; MIPS byte order from the ELF header), checks it against
`SHA256SUMS`, never overwrites an existing `/etc/homed/homed-ble.conf`, copies the
plugin when `/usr/share/homed-web` exists and sets up a systemd or procd service.
It needs `curl` or `wget` with HTTPS. It refuses to touch an installation made from
an `.ipk`/`.deb` package (use the package manager). On OpenWrt 25.12+ (apk, no
opkg) it installs the release's `.apk` package instead (`apk add
--allow-untrusted`, after the `SHA256SUMS` check); `uninstall` runs `apk del`.

### Configuration in short

Edit `/etc/homed/homed-ble.conf` and restart the service:

- `mqtt_host`, `mqtt.username`, `mqtt.password` and a unique `mqtt.client_id`
  (see [Authorization in the MQTT broker](#авторизация-в-mqtt-брокере));
- advertisement sources: the local adapter (`ble`), ESPHome proxies in `sources`
  and/or `discovery` (mDNS) — see [ESPHome Bluetooth proxies](#esphome-bluetooth-proxies),
  [Automatic discovery](#automatic-discovery-of-proxies-mdns) and
  [Several sources](#several-sources-local-adapter-plus-proxies-or-proxies-only)
  for the two setups (local adapter + proxies, or proxies only);
- the default configuration logs to stderr (`log.file_path` is empty), which ends
  up in `logread` / `journalctl`.

### Build from source

Go 1.22 or newer:

```sh
git clone https://github.com/avaksru/ble2homed.git && cd ble2homed
go build -o homed-ble ./cmd/ble2homed
# cross-compile, e.g. for a MIPS little-endian router
CGO_ENABLED=0 GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -trimpath -ldflags "-s -w" -o homed-ble ./cmd/ble2homed
# packages for one target: scripts/package.sh linux-mipsle homed-ble 2.0.0 dist
./homed-ble -config /etc/homed/homed-ble.conf
./homed-ble -version
```

## ⚙️ Конфигурация

Файл конфигурации может быть в формате YAML или JSON.

### Пример конфигурации homed-ble.conf

```json
{
  "log": {
    "level": "warn"
  },
  "retain": false,
  "history": {
    "enabled": false
  },
  "ble": {
    "scan_interval": 20,
    "restart_pause": 40,
    "itag_names": ["iTAG"]
  },
  "web": {
    "enabled": false,
    "port": 8081
  },
  "presence_timeout": 60,
  "mqtt_host": "tcp://127.0.0.1:1883",
  "mqtt_prefix": "homed",
  "mqtt_format_json": true,
  "mqtt": {
    "username": "homed",
    "password": "CHANGE_ME",
    "client_id": "homed-ble-CHANGE_ME",
    "qos": 1
  }
}
```

### Авторизация в MQTT-брокере

Если в `mosquitto.conf` включено `allow_anonymous false`, учётные данные нужно задать во вложенном объекте `mqtt`:

- `mqtt.username` — логин;
- `mqtt.password` — пароль;
- `mqtt.client_id` — идентификатор клиента;
- `mqtt.qos` — QoS для публикаций и LWT, по умолчанию `1`.

Поля `mqtt_user` / `mqtt_password` на верхнем уровне не поддерживаются. `mqtt_host` задаёт адрес брокера и имеет приоритет над `mqtt.broker`, поэтому адрес достаточно указать один раз.

Не рекомендуется встраивать логин и пароль прямо в `mqtt_host` вида `tcp://user:pass@host:1883`: Paho понимает такую форму, но пароль хранится в открытом виде в конфиге и требует percent-кодирования спецсимволов. В логах userinfo теперь маскируется, но явные поля `mqtt.username` / `mqtt.password` всё равно предпочтительнее.

Пример `mosquitto.conf`:

```conf
allow_anonymous false
password_file /etc/mosquitto/passwd
acl_file /etc/mosquitto/acl
```

Пример ACL:

```conf
user homed
topic readwrite homed/#
```

Если включён `per_listener_settings true`, `password_file` и `acl_file` должны быть заданы внутри listener'а, к которому подключается `ble2homed`.

В новых сборках MQTT-клиент использует `SetCleanSession(false)`. Поэтому `client_id` должен быть уникальным для каждой системы: при одинаковом ID (по умолчанию `ble2homed`) брокер разрывает предыдущее соединение, публикует LWT `homed/service/ble = offline` и подписка может не восстановиться. При проблеме `Session taken over` очистите persistent-сессию mosquitto или перезапустите брокер.

### ESPHome Bluetooth proxies

Besides the local adapter, ble2homed can receive raw advertisements from ESPHome
Bluetooth proxies over the native API (TCP port 6053), with or without API
encryption. The proxy must report the raw advertisements feature flag.

```json
"ble": {
  "enabled": true
},
"sources": [
  {"host": "192.168.1.50"},
  {"host": "proxy-kitchen.lan", "port": 6053, "name": "kitchen", "keepalive": 20, "passive_scan": false},
  {"host": "192.168.1.51", "name": "bedroom", "key": "BASE64_ENCRYPTION_KEY_OF_THE_DEVICE"}
]
```

- `host` (required) — IP address or host name of the proxy.
- `port` — native API port, default `6053`.
- `name` — source ID used in logs, in the `source` field of devices and in `status/ble`; defaults to the name the device reports.
- `keepalive` — ping interval in seconds (5-3600, default 20).
- `passive_scan` — keep the proxy scanner passive instead of requesting active scanning.
- `key` — the encryption key of the device (the `key` under `api.encryption` in its
  ESPHome configuration), in base64. With a key the connection is encrypted (Noise);
  without one it is plaintext. The key of the source and the setting of the device
  have to agree: a device with a key refuses a source without one, and a device
  without a key does not accept a source that sends one. Both are logged as an
  error that names the mismatch and retried, like an unreachable proxy. The key
  is never written to the log.
- `ble.enabled: false` turns the local adapter off (it is on when the key is absent).
  If the local adapter is unavailable but proxies are configured, ble2homed logs a
  warning and continues with the proxies.

All sources run in parallel; an unreachable proxy is retried with backoff (2 s up to 5 min).

### Automatic discovery of proxies (mDNS)

Instead of (or in addition to) listing proxies in `sources`, ble2homed can find
them on the local network: ESPHome devices announce themselves over mDNS as
`_esphomelib._tcp`. Discovery is off by default; turn it on with:

```json
"discovery": {
  "mdns": true,
  "interfaces": ["br-lan"],
  "interval": 60,
  "forget_after": 3600,
  "include": ["xzg-*", "bt-proxy-*"],
  "exclude": ["*-test"],
  "keys": {"living-room-proxy": "BASE64_ENCRYPTION_KEY_OF_THE_DEVICE"},
  "passive_scan": false,
  "keepalive": 20
}
```

- `mdns` — turn discovery on.
- `interfaces` — network interfaces the query is sent on (on OpenWrt usually
  `br-lan`); empty means the interface the system picks for multicast. Only IPv4 is used.
- `interval` — seconds between queries (at least 10, default 60).
- `forget_after` — seconds after which the source of a device that is offline
  and no longer answers mDNS is removed (default 3600; `-1` keeps it until restart).
- `include` / `exclude` — shell patterns (`*`, `?`, `[...]`, case-insensitive)
  matched against the mDNS name of the device; with `include` set only matching
  devices are used, `exclude` always wins.
- `keys` — API encryption keys (base64) by mDNS name, friendly name or MAC address
  of the device (`"aa:bb:cc:dd:ee:ff"` or `"aabbccddeeff"`). Keys are never logged.
- `passive_scan`, `keepalive` — as for a configured source, applied to every
  discovered one.

Every device that answers becomes a source with `"discovered": true` in
`status/ble`; the ID is its mDNS name (for example `xzg-210f`), the address and
port come from the mDNS answer. How it behaves:

- **Configured proxies are not duplicated.** A device whose address, host name,
  source ID or MAC address matches an entry of `sources` is left to that entry.
- **Not every ESPHome device is a Bluetooth proxy.** The device is connected once;
  if its `DeviceInfo` does not report the raw advertisements feature, the source
  stays in the list, offline with `not a Bluetooth proxy`, and the device is not
  connected again (until its firmware version changes or ble2homed restarts).
  Use `include`/`exclude` to keep such devices out of the list.
- **Encryption.** A device that announces `api_encryption` and has no entry in
  `keys` is not connected at all; its source is offline with
  `no key: the device uses API encryption; add its key to discovery.keys`.
  The same happens when a device without a key turns out to require encryption.
- **A device that goes away** keeps its source: it is shown offline and reconnects
  on its own when the device is back. Only after `forget_after` without an mDNS
  answer while offline is it removed.
- **A new address** (DHCP) is followed: once the source is offline and the device
  answers from another address, the source is recreated there with the same ID.

The mDNS client is [hashicorp/mdns](https://github.com/hashicorp/mdns); it does
not need avahi or umdns on the host, but the firewall must let multicast UDP
port 5353 in on the chosen interface (the default `lan` zone of OpenWrt accepts it;
no firewall change was needed on the test router).
It adds about 0.65 MB to a stripped linux/mipsle binary.

The homed-web **Sources** page marks discovered sources with `auto` next to the type.

### Several sources: local adapter plus proxies, or proxies only

Two setups are supported:

- **Local adapter + proxies** — a router with a built-in Bluetooth adapter and any
  number of proxies. Leave `ble.enabled` out (or set it to `true`) and list the
  proxies in `sources`. The adapter is a source like the proxies, with the ID `local`.
- **Proxies only** — a host without Bluetooth. Set `"ble": {"enabled": false}`:
  the adapter is not opened at all (no BlueZ/D-Bus access, no scanner errors).
  Without the key, a missing adapter is logged once as a warning and the proxies
  are used.

Every source connects and reconnects on its own; a proxy that stays unreachable is
logged once and then retried quietly.

When several sources hear the same device:

- **Deduplication** — the same advertisement (same MAC and the same manufacturer
  and service data) received by several sources, or repeated by one source,
  within 2 s is processed once.
- **Best source** — each device is attributed to the source that hears it best,
  by a moving average of the RSSI. Another source has to be better by more than
  6 dB to take over, so a device between two proxies does not flap; a source that
  has not heard the device for 30 s no longer counts.

The device topics carry the result in addition to the existing fields:

- `fd/ble/<device>` — `rssi` and `source` (ID of the best source);
- `device/ble/<device>` — `{"lastSeen":…,"status":"online","rssi":-71,"source":"kitchen"}`.

`status/ble` gets a `sources` list, published when a source goes online or
offline and refreshed every minute:

```json
"sources": [
  {"id": "local", "type": "local", "online": true, "name": "hci0",
   "rate": 10.7, "total": 543, "lastSeen": 1796794467, "since": 1796794408},
  {"id": "kitchen", "type": "esphome", "online": true, "host": "192.168.1.50:6053",
   "name": "xzg-dfc7", "version": "2026.5.1", "model": "XZG", "featureFlags": 127,
   "rate": 13, "total": 709, "lastSeen": 1796794467, "since": 1796794408},
  {"id": "bedroom", "type": "esphome", "online": false, "host": "192.168.1.51:6053",
   "encrypted": true, "rate": 0, "total": 0, "since": 1796794411,
   "lastError": "connect: dial tcp 192.168.1.51:6053: connect: no route to host"}
]
```

`rate` is advertisements per second received from the source before
deduplication, `total` the count since start, `lastSeen` and `since` (last state
change) are Unix times.

### homed-web plugin

`homed-web/plugin` is a plugin for the HOMEd web interface (`install.sh` and the
`.ipk`/`.apk`/`.deb` packages install it to `/usr/share/homed-web/plugin`). It needs a homed-web version that loads plugins from
`plugin/js` (`registerPlugin`): it was checked with homed-web 2.25.2; homed-web 2.9.4
has no plugin support. Reload the page after installing it.

- **Device list** — `Source` (the best source of the device), `RSSI` (green from
  -70 dBm up, orange down to -85 dBm, red below) and `Seen` columns.
- **Device page** — source, RSSI and last seen.
- **Sources** (menu) — the sources from `status/ble`: online state, type, proxy
  host, ESPHome name/version/model, feature flags (hover for the decoded list),
  Noise encryption, advertisements per second, last advertisement and last error.
  It is rebuilt on every `status/ble` message (on state changes and every minute).

Messages of older ble2homed versions without `rssi`, `source` or `sources` show an
empty value. Tests of the formatting helpers: `node --test test/web/`.

### Интервалы BLE-сканирования

Параметры задаются в секундах:

- `ble.scan_interval` — длительность одного цикла сканирования. `0` означает непрерывное сканирование без таймаута.
- `ble.restart_pause` — пауза между циклами. Имеет смысл только при `scan_interval > 0`.

Для шлюзов Geniatech GTW360 с модулем Ampak AP6255 (Broadcom BCM43455), где Wi‑Fi и BLE делят 2,4 ГГц и общую антенну, рекомендуется:

```json
"ble": {
  "scan_interval": 10,
  "restart_pause": 10
}
```

| `scan_interval` | `restart_pause` | Поведение |
|---:|---:|---|
| `10` | `10` | Рекомендуется: 10 с сканирования, 10 с паузы для Wi‑Fi |
| `15` | `5` | Больше свежести BLE, меньше запаса для Wi‑Fi |
| `0` | `0` | Непрерывное сканирование; также работает, но без пауз |
| `20` | `40` | Старый пример из документации; слишком долги BLE-пробел |

## 📄 Лицензия

MIT