# Project description

Read this file before changing behavior. Entries are intentional. Do not delete, weaken, or simplify an entry unless the user explicitly retracts it. If code and this file disagree, do not clean the code up to match a guess — the recorded decision stands until the user changes it.

## Features

### F1. Target filter

Интерфейс фильтрации кампаний по таргетам — `domain.CampaignTargetFilter`. Реализация на битмапах лежит в `internal/app/services/targetfilter/bitmap`, имя пакета остаётся `targetfilter`. Сначала работает в памяти. Дальше схему таргетов в базе не трогать, пока этот сервис не работает. `open` в базу не пишется. `Init` создаёт отдельный индекс на `url`, `video`, `native` и `display`. У форматов разные таргеты: общие факты — `domain.BidRequestFacts`, у каждого формата свои факты (`URLBidRequestFacts`, `VideoBidRequestFacts`, `NativeBidRequestFacts`, `DisplayBidRequestFacts`) и свой индекс (`URLTargetIndex`, `VideoTargetIndex`, `NativeTargetIndex`, `DisplayTargetIndex`). Факты запроса — явные поля, не map.

- Status: active
- Do not:
  - Не переносить `open` в таблицу.
  - Не добавлять общий справочник таргетов вместо сервиса.
  - Не собирать форматы в одну map или прослойку `branch`.
  - Не прятать факты запроса в map флагов.
  - Не называть фильтр `Service`, индекс `Index`, а факты запроса `Request`.
  - Не переименовывать пакет битмапов в `bitmap`.
  - Не тащить roaring в домен.
  - Не сводить таргеты форматов в один общий индекс и один общий набор фактов.
- Recorded: 2026-11-16

### F2. Креативы

Подформатов нет. Display — обычный баннер: картинка или iframe, видео-баннера нет, in-banner определяется video placement. Видео-креатив — одна таблица `video_creative_settings`: по `vast_url` запрашивается VAST, из него сохраняются mimes, duration и размеры. URL-креатив открывается через `tab_behavior`: `redirect_302` или `intermediate_page`. Native сверяется с настройками креатива после битмапа кампаний. Коды ассетов лежат в `native_asset_types`. Код меньше 500 — общий IAB-ассет без аукциона, эти строки вставлены миграцией. Код 500 и выше принадлежит одному аукциону. У кода есть kind (`title`, `text`, `sponsored`, `cta`, `rating`, `likes`, `downloads`, `price`, `sale_price`, `phone`, `address`, `display_url`, `html`, `icon`, `image`, `video`). Рекламодатель в редакторе видит общие IAB-ассеты и коды своего аукциона. У ассета креатива есть `required`: такой ассет обязательно уходит в ответ. Клик объявления — `link_url` и `clicktrackers`, показы и viewability — строки `native_creative_eventtrackers` (`event`, `method`, `url`). `adomain` лежит на креативе и блокируется запросом `badv` после битмапа, не внутри него.

- Status: active
- Do not:
  - Не возвращать `sub_format`.
  - Не заводить видео-баннер и `display_vast`.
  - Не делить видео на отдельные таблицы media file и vast tag.
  - Не класть `badv` и `adomain` в `campaign_targets`.
  - Не зашивать коды нативных ассетов в enum. Новый код 500+ — строка в `native_asset_types` конкретного аукциона.
  - Не привязывать дефолтные IAB-коды меньше 500 к аукциону.
- Superseded:
  - Не делать каталог кодов общим на все аукционы. С 2026-11-17 общие только коды меньше 500.
- Recorded: 2026-11-17

## Decisions
