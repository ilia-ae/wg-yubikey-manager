<div align="center">

# 🔐 WG YubiKey Manager

**Безопасное управление WireGuard VPN с аппаратным хранением ключей на YubiKey**

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Wails](https://img.shields.io/badge/Wails-v2.11-DF0000?style=flat-square&logo=wails&logoColor=white)](https://wails.io/)
[![Svelte](https://img.shields.io/badge/Svelte-4.2-FF3E00?style=flat-square&logo=svelte&logoColor=white)](https://svelte.dev/)
[![Vite](https://img.shields.io/badge/Vite-5.4-646CFF?style=flat-square&logo=vite&logoColor=white)](https://vitejs.dev/)
[![Platform](https://img.shields.io/badge/platform-macOS%2012%2B-000000?style=flat-square&logo=apple&logoColor=white)](https://www.apple.com/macos/)
[![YubiKey](https://img.shields.io/badge/YubiKey-5%20Series-84BD00?style=flat-square&logo=yubico&logoColor=white)](https://www.yubico.com/)
[![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE)

[**English**](README.md) | [**Русский**](README_RU.md)

<br>

<img src="resources/appicon.png" alt="WG YubiKey Manager" width="128">

*Нативное macOS-приложение для управления VPN-туннелями WireGuard с аппаратной безопасностью YubiKey — ваши приватные ключи никогда не касаются диска.*

</div>

---

## ✨ Возможности

### 🔑 Аппаратная безопасность ключей
- **Хранение в YubiKey PIV** — приватные ключи WireGuard шифруются и хранятся в PIV-слотах YubiKey (`5f0001`–`5f00ff`)
- **Расшифровка по PIN** — ключи расшифровываются в памяти только в момент подключения через GPG + AES-256
- **Нулевое присутствие на диске** — приватные ключи никогда не записываются на диск, хранятся только в оперативной памяти
- **Реестр слотов** — автоматическое управление метаданными в слоте YubiKey `5fc10f`

### 🌐 Управление VPN-туннелями
- **Подключение в один клик** — полный цикл управления WireGuard-туннелями
- **Статистика в реальном времени** — handshake, трафик (RX/TX), задержка, информация о пире, аптайм
- **Несколько туннелей** — управление множеством конфигураций WireGuard из одного интерфейса
- **Импорт конфигов** — вставка текста или загрузка `.conf`-файлов с автоматической валидацией
- **Автообнаружение** — сканирование YubiKey для поиска сохранённых конфигураций и синхронизация

### 🖥️ Нативный macOS-интерфейс
- **Прозрачное окно** — нативный UI с эффектом стекла и поддержкой тёмной/светлой темы
- **Иконка в меню-баре** — постоянный индикатор статуса (● подключён / ◯ отключён)
- **Повышение привилегий** — однократная настройка sudoers через `osascript`, без повторных паролей
- **Бандл macOS-приложения** — дистрибутив `.app` с корректным `Info.plist` и иконкой

---

## 🏗️ Архитектура

```
┌─────────────────────────────────────────────────────────────┐
│                    WG YubiKey Manager                       │
├──────────────────────┬──────────────────────────────────────┤
│  Фронтенд (Svelte)  │         Бэкенд (Go)                 │
│                      │                                      │
│  ┌────────────────┐  │  ┌──────────────────────────────┐   │
│  │   App.svelte   │──┼──│  internal/app/app.go          │   │
│  │   StatusBar    │  │  │    ├── Connect / Disconnect   │   │
│  │   TunnelList   │  │  │    ├── Import / Delete        │   │
│  │   TunnelCard   │  │  │    └── GetStatus / emitStatus │   │
│  │   PinDialog    │  │  ├──────────────────────────────┤   │
│  │   ImportDialog │  │  │  internal/yubikey/            │   │
│  │   TokenInfo    │  │  │    ├── Чтение/запись PIV      │   │
│  └────────────────┘  │  │    ├── GPG шифрование        │   │
│                      │  │    └── Управление реестром    │   │
│  Wails Runtime       │  ├──────────────────────────────┤   │
│  (JS-биндинги)       │  │  internal/wireguard/          │   │
│                      │  │    ├── Парсинг конфигов (INI) │   │
│                      │  │    └── Валидация              │   │
│                      │  ├──────────────────────────────┤   │
│                      │  │  internal/tunnel/             │   │
│                      │  │    └── Состояние туннеля     │   │
│                      │  ├──────────────────────────────┤   │
│                      │  │  internal/privilege/          │   │
│                      │  │    └── sudo + sudoers         │   │
│                      │  ├──────────────────────────────┤   │
│                      │  │  internal/tray/               │   │
│                      │  │    └── macOS NSStatusItem     │   │
│                      │  └──────────────────────────────┘   │
├──────────────────────┴──────────────────────────────────────┤
│           macOS (wireguard-go, wg, ykman, gpg)              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📋 Системные требования

| Зависимость | Версия | Установка |
|---|---|---|
| **macOS** | 12.0+ (Monterey) | — |
| **Go** | 1.25+ | [go.dev/dl](https://go.dev/dl/) |
| **Node.js** | 18+ | `brew install node` |
| **YubiKey** | 5 Series (PIV) | [yubico.com](https://www.yubico.com/) |
| **ykman** | latest | `brew install ykman` |
| **GnuPG** | 2.x | `brew install gnupg` |
| **WireGuard** | latest | `brew install wireguard-go wireguard-tools` |
| **Wails CLI** | v2 | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |

### Быстрая установка (Homebrew)

```bash
brew install go node ykman gnupg wireguard-go wireguard-tools
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

---

## 🚀 Быстрый старт

### Клонирование

```bash
git clone https://github.com/razqqm/wg-yubikey-manager.git
cd wg-yubikey-manager
```

### Режим разработки

```bash
wails dev
```

Запускает приложение с горячей перезагрузкой для фронтенда и бэкенда.

### Сборка

```bash
make build
```

Создаёт бинарный файл `build/wg-yubikey-manager`.

### Сборка macOS App Bundle

```bash
./build-app.sh
```

Создаёт `build/WG YubiKey Manager.app` — перетащите в `/Applications/` для установки.

### Установка

```bash
cp -r "build/WG YubiKey Manager.app" /Applications/
```

---

## 📖 Использование

### Первый запуск

1. **Вставьте YubiKey** в USB-порт
2. **Запустите приложение** — оно однократно запросит пароль администратора для установки sudoers-правила
3. В меню-баре появится ◯ (отключён)

### Импорт конфигурации WireGuard

1. Нажмите **Import** в приложении
2. Вставьте содержимое `.conf`-файла или выберите файл
3. Введите имя для туннеля
4. Введите **PIN YubiKey** — конфигурация будет зашифрована и сохранена на YubiKey
5. Конфигурация автоматически валидируется перед импортом

### Подключение к туннелю

1. Нажмите **Connect** на карточке туннеля
2. Введите **PIN YubiKey**
3. Приложение расшифрует ключ с YubiKey → запустит `wireguard-go` → настроит маршруты и DNS
4. Иконка в меню-баре изменится на ● (подключён) с именем туннеля
5. Появится live-статистика: время handshake, трафик, задержка, информация о пире

### Отключение

Нажмите **Disconnect** — туннель будет закрыт, маршруты удалены, DNS-резолвер очищен.

### Синхронизация с YubiKey

Нажмите **Sync** — приложение просканирует все PIV-слоты, найдёт сохранённые конфигурации, перестроит реестр и синхронизирует с локальным состоянием. Полезно при переходе на новую машину.

---

## 📁 Структура проекта

```
wg-yubikey-manager/
├── cmd/
│   └── wg-yubikey-manager/
│       └── main.go                 # Инициализация Wails-приложения (окно 480×640)
├── internal/
│   ├── app/
│   │   └── app.go                  # Основная логика: Connect, Disconnect, Import, Stats
│   ├── config/
│   │   └── manager.go              # Персистентность JSON-конфигов (~/.config/wg-yubikey-manager/)
│   ├── privilege/
│   │   └── escalation.go           # Установка sudoers + выполнение sudo без пароля
│   ├── tray/
│   │   └── tray_darwin.go          # macOS NSStatusItem через CGO (Cocoa)
│   ├── tunnel/
│   │   └── manager.go              # Потокобезопасное состояние активного туннеля (mutex)
│   ├── wireguard/
│   │   └── wireguard.go            # Парсер WireGuard INI + валидация
│   └── yubikey/
│       └── manager.go              # Операции YubiKey PIV (ykman + gpg)
├── pkg/
│   └── models/
│       ├── tunnel.go               # TunnelDefinition, TunnelInfo, AppStatus
│       ├── wireguard.go            # WireGuardConfig, Interface, Peer
│       └── yubikey.go              # YubiKeyInfo, KeySlot, TokenInfo
├── frontend/
│   ├── embed.go                    # Go embed для production-ассетов
│   ├── index.html                  # HTML точка входа
│   ├── package.json                # Зависимости Svelte + Vite
│   ├── vite.config.js              # Конфигурация Vite + плагин Svelte
│   └── src/
│       ├── main.js                 # Точка монтирования Svelte
│       ├── App.svelte              # Корневой компонент, оркестрация состояния
│       ├── style.css               # Дизайн-система (тёмная/светлая тема, glassmorphism)
│       └── components/
│           ├── StatusBar.svelte    # Индикаторы статуса YubiKey и туннеля
│           ├── TokenInfo.svelte    # Использование слотов, кнопки Sync/Import
│           ├── TunnelList.svelte   # Список туннелей с формой добавления
│           ├── TunnelCard.svelte   # Карточка туннеля с live-статистикой
│           ├── PinDialog.svelte    # Модальное окно ввода PIN (Enter/Esc)
│           └── ImportDialog.svelte # Импорт конфигурации (вставка/загрузка + валидация)
├── resources/                      # Иконка приложения (appicon.icns)
├── build/                          # Результаты сборки
├── go.mod                          # Go-модуль (github.com/razqqm/wg-yubikey-manager)
├── wails.json                      # Конфигурация фреймворка Wails
├── Makefile                        # Автоматизация сборки
└── build-app.sh                    # Скрипт создания macOS .app бандла
```

---

## 🔒 Модель безопасности

### Хранение ключей

```
┌────────────┐      GPG AES-256      ┌──────────────┐
│  WireGuard │ ──── encrypt(PIN) ──► │  YubiKey PIV  │
│  .conf     │                       │  slot 5fXXXX  │
└────────────┘                       └──────────────┘
       ▲                                    │
       │        при подключении             │
       └────── decrypt(PIN, в памяти) ──────┘
```

- **При импорте**: конфигурация шифруется GPG (AES-256, PIN как парольная фраза) и записывается в PIV-слот YubiKey
- **При подключении**: конфигурация расшифровывается из YubiKey в памяти, парсится в Go, приватный ключ передаётся через stdin в `wg set`
- **Никогда на диске**: приватные ключи существуют только в RAM во время активной сессии

### Повышение привилегий

1. При первом запуске `EnsureSudoers()` устанавливает `/etc/sudoers.d/wg-yubikey` через `osascript` (системный диалог авторизации macOS)
2. Все последующие привилегированные операции (`wireguard-go`, `wg`, `route`, DNS-резолвер) используют `sudo -n` (без пароля)
3. Операции YubiKey (`ykman`, `gpg`) выполняются от текущего пользователя — sudo не требуется

### Модель угроз

| Угроза | Защита |
|---|---|
| Кража ключей с диска | Ключи никогда не записываются на диск |
| Извлечение ключей из памяти | Ключи очищаются после установки туннеля |
| Несанкционированная активация туннеля | PIN YubiKey требуется при каждом подключении |
| Физическая кража YubiKey | PIN-защита (блокировка после N попыток) |
| Злоупотребление повышением привилегий | Правило sudoers ограничено конкретными командами |

---

## ⚙️ Конфигурация

### Конфигурация приложения

Хранится в `~/.config/wg-yubikey-manager/`:

| Файл | Назначение |
|---|---|
| `tunnels.json` | Определения туннелей (маппинг имя ↔ тег слота YubiKey) |

### Разметка YubiKey

| Слот | Назначение |
|---|---|
| `5fc10f` | Реестр — JSON-массив пар `{name, tag}` |
| `5f0001` – `5f00ff` | Зашифрованные конфигурации WireGuard (до 255 туннелей) |

### DNS-резолверы

Для каждого туннеля создаётся DNS-резолвер `/etc/resolver/{tunnelName}` при подключении и удаляется при отключении.

---

## 🛠️ Разработка

### Цели Makefile

| Цель | Описание |
|---|---|
| `make frontend` | Сборка только фронтенда (npm install + npm run build) |
| `make build` | Полная сборка (фронтенд + Go-бинарник) |
| `make run` | Сборка и запуск |
| `make clean` | Очистка артефактов сборки, node_modules, dist |
| `make test` | Запуск Go-тестов |
| `make lint` | Запуск golangci-lint |

### Технологический стек

| Слой | Технология |
|---|---|
| Бэкенд | Go 1.25 |
| Фронтенд | Svelte 4, Vite 5 |
| Мост | Wails v2 (WebView + Go-биндинги) |
| Нативный UI | Cocoa через CGO (NSStatusItem) |
| Криптография | GnuPG (AES-256 симметричное шифрование) |
| Аппаратное обеспечение | YubiKey PIV через CLI `ykman` |
| VPN | `wireguard-go` + CLI `wg` |

### API фронтенда

Фронтенд взаимодействует с Go-бэкендом через Wails-биндинги:

```javascript
// Подключение
await window.go.app.App.Connect(tunnelName, pin)
await window.go.app.App.Disconnect()

// Статус
const status = await window.go.app.App.GetStatus()

// Управление туннелями
await window.go.app.App.AddTunnel(name, tag)
await window.go.app.App.RemoveTunnel(name)

// Операции YubiKey
const tokenInfo = await window.go.app.App.LoadFromToken(pin)
await window.go.app.App.ImportConfig(pin, name, configText)
await window.go.app.App.DeleteFromToken(pin, name)
const slot = await window.go.app.App.GetNextFreeSlot(pin)

// События в реальном времени
window.runtime.EventsOn('status:update', (status) => { ... })
```

---

## 🤝 Участие в разработке

Мы приветствуем вклад в проект! Смотрите [CONTRIBUTING_RU.md](CONTRIBUTING_RU.md) для руководства.

---

## 📜 Лицензия

Проект лицензирован под MIT License — подробнее в файле [LICENSE](LICENSE).

---

## 🙏 Благодарности

- [Wails](https://wails.io/) — фреймворк Go + веб-фронтенд
- [Svelte](https://svelte.dev/) — реактивный UI-компилятор
- [WireGuard](https://www.wireguard.com/) — современный VPN-протокол
- [Yubico](https://www.yubico.com/) — аппаратные ключи безопасности
- [GnuPG](https://gnupg.org/) — набор инструментов шифрования

---

<div align="center">

**Создано с ❤️ для пользователей VPN, заботящихся о безопасности**

*Ваши ключи, ваше устройство, ваш контроль.*

</div>
