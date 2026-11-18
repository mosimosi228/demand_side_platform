# Project description

Read this file before changing behavior. Entries are intentional. Do not delete, weaken, or simplify an entry unless the user explicitly retracts it. If code and this file disagree, do not clean the code up to match a guess — the recorded decision stands until the user changes it.

## Features

### F1. Target filter

Интерфейс фильтрации кампаний по таргетам — `domain.CampaignTargetFilter`. Реализация на битмапах лежит в `internal/app/service/targetfilter/bitmap`, имя пакета остаётся `targetfilter`. Отдельной папки `services` нет. Сначала работает в памяти. Дальше схему таргетов в базе не трогать, пока этот сервис не работает. `open` в базу не пишется. `Init` создаёт отдельный индекс на `url`, `video`, `native` и `display`. У форматов разные таргеты: общие факты — `domain.BidRequestFacts`, у каждого формата свои факты (`URLBidRequestFacts`, `VideoBidRequestFacts`, `NativeBidRequestFacts`, `DisplayBidRequestFacts`) и свой индекс (`URLTargetIndex`, `VideoTargetIndex`, `NativeTargetIndex`, `DisplayTargetIndex`). Факты запроса — явные поля, не map.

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
  - Не возвращать папку `internal/app/services`.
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

### F3. Hot path аукциона

На bid path аукцион, кампания и креатив читаются из доменных DTO в `internal/domain/hot.go`, не из строк sqlc. Кампания хранится один раз и адресуется `bit_id`. Аукцион держит `CampaignBits`. Креатив каждого формата — свой тип.

Проход аукциона — `POST /api/v1/auctions/{id}/bid`. Тело запроса — OpenRTB BidRequest, ответ — OpenRTB BidResponse, как в adexchange. Нет ставки — 204. Аукцион сначала берётся из LRU-кэша; промах читает строку и `bit_id` кампаний. Создание, удаление и связь кампании с аукционом сбрасывают этот ключ. Статус не `active` — проход не начинается. Дальше пайплайн только формата аукциона: url, video (`imp.video`), native (`imp.native`) или display (`imp.banner`).

Сервис аукциона и `CampaignTargetFilter` глобальные, в роутер не передаются. Фильтр пересобирается отдельно и подменяется через `auction/filter.SetCampaignTargetFilter`. `Run` только читает аукцион, проверяет статус и вызывает пайплайн формата. Пайплайн формата лежит в `internal/app/service/auction/pipeline/<format>` и регистрируется в его `init.go` (`pipeline/url/init.go`, `video`, `native`, `display`). Следующий шаг того же формата добавляется через `url.Add` и такие же `Add` у video, native, display.

`CheckAuctionCategories` — первый шаг каждого формата. Он сравнивает категории аукциона с `site.cat` или `app.cat`. Сайт или приложение с `IAB25-3` или его подкатегорией (`IAB25-3-…`) не проходит в аукцион без `IAB25-3`: ответа нет, это не ошибка. Категории кампаний этот шаг не смотрит.

- Status: active
- Do not:
  - Не тащить `mapping` и `pgtype` в доменные DTO.
  - Не дублировать тело кампании внутрь каждого аукциона.
  - Не сваливать креативы форматов в одну структуру.
  - Не класть факты всех форматов в один проход.
  - Не отвечать на bid своим JSON вместо OpenRTB BidResponse.
  - Не вшивать следующий отсев кампаний в чтение аукциона или в шаг таргетфильтра.
  - Не передавать сервис аукциона и фильтр в роутер.
  - Не зашивать `Read` формата в `Run` и не регистрировать пайплайны из `app.go`.
  - Не держать шаги пайплайна в файле основной логики сервиса.
  - Не резать кампании внутри `CheckAuctionCategories`.
- Superseded:
  - Не писать сам проход аукциона. С 2026-11-17 проход есть.
  - Каталог в памяти без кэша. С 2026-11-17 аукцион читается из LRU и сбрасывается на записи.
  - Шаги `AddURL`, `AddVideo`, `AddNative`, `AddDisplay` на экземпляре сервиса. С 2026-11-17 шаги регистрирует `init.go` пакета формата.
- Recorded: 2026-11-17

### F4. Списки кампаний и словарь источников

Два шага пайплайна каждого формата после фильтра таргетов: сначала вайтлист, потом блеклист. Пустой тип не режет. Типы (`ip`, `site`, `spot`, `domain`, `source`) через и, значения внутри типа через или. Совпадение с блеклистом снимает кампанию. Нет значения в запросе — вайтлист этого типа не пройден, блеклист от пустоты не срабатывает.

Источники запроса: IP из `device.ip`, иначе `device.ipv6`, в списке CIDR, IPv4 не сравнивается с IPv6. Site id — `site.id` или `app.id`. Spot id — `imp[0].tagid`. Домен — `site.domain` или `app.domain`, без регистра и без поддоменов. Id сравниваются с регистром. `wseat` в эти списки не входит.

Источник запроса — `source.ext.id` и `source.ext.name`. Словарь: `id uuid`, уникальный `source_id`, `name`, `status status_type`. Первая запись через `GetOrLoad` ставит `moderated` и сразу лежит в кеше. Повторный `source_id` строку не создаёт, `name` не меняет, даже если первое имя пустое. Модерация пишет статус в тот же кеш, не через `GetOrLoad`. Кампании подбираются только при `active`. Проверка стоит после категорий и до фильтра таргетов: нет `source.ext.id` или статус не `active` — кампании не подбираются, списки не смотрятся.

Таблица списков: `campaign_id`, `campaign_list_kind` (`whitelist`, `blacklist`), `campaign_list_type` (`ip`, `site`, `spot`, `domain`, `source`), `value text`. Для источника в `value` внутренний `id` словаря, имени в этой таблице нет. На bid path списки не читаются из базы: они в памяти по `bit_id` и подменяются целиком.

- Status: active
- Do not:
  - Не класть эти списки в `campaign_targets`.
  - Не сравнивать источник по `source.ext.name`, `publisher.id` или `wseat`.
  - Не читать списки кампаний из базы на bid path.
  - Не обновлять `name` источника после первой вставки.
  - Не подбирать кампании, пока источник не `active`.
- Recorded: 2026-11-18

## Decisions

### D1. SQL queries

Запросы к базе — sqlc в `sql/queries`, сгенерированный пакет `internal/infra/db/maps`. Строк SQL в Go нет.

- Status: active
- Do not:
  - Не писать SQL в Go.
  - Не класть запросы мимо `sql/queries`.
- Recorded: 2026-11-17
