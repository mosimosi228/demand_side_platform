# Native

Аукцион формата native. В показе обязателен `imp[0].native`. Тело запроса native — строка JSON в `native.request`, с обёрткой `{"native":...}` или без неё. Общие таргеты — в [README](README.md). Пример — in-web. Для in-app замените `site` на `app` из [video.md](video.md).

Два поля native являются таргетами кампании и берутся числом как в запросе:

| Поле | Значения OpenRTB Native 1.2 |
| --- | --- |
| `context` | `1` контент, `2` соцсеть, `3` продукт |
| `plcmttype` | `1` в ленте, `2` в единице контента, `3` вне основного контента, `4` виджет рекомендаций |

`pos` внутри native-запроса сравнивается с позициями креатива. Обязательный ассет (`required: 1`) должен найтись у креатива. `title.len` ограничивает длину заголовка. Картинка `img.type` `1` — иконка, `3` — основное изображение; `w`/`wmin`/`h`/`hmin` и `mimes` сверяются с ассетом. Версия в примере `1.2`.

## Запрос

```json
{
  "id": "req-native-1",
  "imp": [
    {
      "id": "imp-1",
      "bidfloor": 0.8,
      "bidfloorcur": "USD",
      "secure": 1,
      "tagid": "spot-native-1",
      "native": {
        "ver": "1.2",
        "request": "{\"native\":{\"ver\":\"1.2\",\"context\":1,\"plcmttype\":1,\"pos\":1,\"assets\":[{\"id\":1,\"required\":1,\"title\":{\"len\":50}},{\"id\":2,\"required\":1,\"img\":{\"type\":3,\"wmin\":200,\"hmin\":200,\"mimes\":[\"image/jpeg\",\"image/png\"]}},{\"id\":3,\"required\":0,\"img\":{\"type\":1,\"w\":50,\"h\":50}},{\"id\":4,\"required\":1,\"data\":{\"type\":2,\"len\":40}},{\"id\":5,\"required\":0,\"data\":{\"type\":12,\"len\":15}}]}}"
      }
    }
  ],
  "site": {
    "id": "site-1",
    "name": "Publisher",
    "domain": "publisher.example",
    "page": "https://publisher.example/feed",
    "keywords": "news, world",
    "kwarray": ["breaking"],
    "cat": ["IAB12"]
  },
  "device": {
    "ua": "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36",
    "ip": "203.0.113.10",
    "ipv6": "2001:db8::10",
    "geo": { "country": "USA" },
    "carrier": "MTS",
    "make": "Google",
    "model": "Pixel 8",
    "os": "Android",
    "osv": "14",
    "language": "ru",
    "devicetype": 4,
    "connectiontype": 6,
    "sua": {
      "browsers": [
        { "brand": "Google Chrome", "version": ["131", "0", "6778", "135"] }
      ],
      "platform": { "brand": "Android", "version": ["14"] },
      "mobile": 1,
      "model": "Pixel 8"
    },
    "ext": { "isp": "Rostelecom" }
  },
  "user": { "id": "user-1" },
  "source": {
    "ext": { "id": "ssp-42", "name": "Example SSP" }
  },
  "wseat": ["33333333-3333-4333-8333-333333333333"],
  "bseat": [],
  "bcat": ["IAB25-3"],
  "badv": ["blocked.example"],
  "at": 1,
  "cur": ["USD"],
  "tmax": 120
}
```

Таргеты устройства, площадка `site-1`, спот `spot-native-1`, домен, источник `ssp-42` и слова `news`, `world`, `breaking` читаются так же, как у баннера. Сверх этого native таргетируется `context` `1` и `plcmttype` `1`.

Разобранное тело `native.request`:

```json
{
  "native": {
    "ver": "1.2",
    "context": 1,
    "plcmttype": 1,
    "pos": 1,
    "assets": [
      { "id": 1, "required": 1, "title": { "len": 50 } },
      { "id": 2, "required": 1, "img": { "type": 3, "wmin": 200, "hmin": 200, "mimes": ["image/jpeg", "image/png"] } },
      { "id": 3, "required": 0, "img": { "type": 1, "w": 50, "h": 50 } },
      { "id": 4, "required": 1, "data": { "type": 2, "len": 40 } },
      { "id": 5, "required": 0, "data": { "type": 12, "len": 15 } }
    ]
  }
}
```

`data.type` `2` — спонсор, `12` — текст кнопки. Обязательны заголовок, основное изображение и спонсор.

## Ответ

`mtype` `4`. `adm` — строка JSON Native 1.2. `link.url` — `/bid/click`. Показ — `eventtrackers` с `event` `1`. `w` и `h` у ставки нет.

```json
{
  "id": "req-native-1",
  "seatbid": [
    {
      "bid": [
        {
          "id": "6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "impid": "imp-1",
          "price": 1.2,
          "nurl": "https://dsp.example/bid/win?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "lurl": "https://dsp.example/bid/loss?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "adm": "{\"native\":{\"ver\":\"1.2\",\"assets\":[{\"id\":1,\"required\":1,\"title\":{\"text\":\"Sale\"}},{\"id\":2,\"required\":1,\"img\":{\"type\":3,\"url\":\"https://dsp.example/media/native.jpg\",\"w\":600,\"h\":400}},{\"id\":4,\"required\":1,\"data\":{\"type\":2,\"value\":\"Advertiser\"}}],\"link\":{\"url\":\"https://dsp.example/bid/click?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f\",\"clicktrackers\":[\"https://advertiser.example/clk\"]},\"eventtrackers\":[{\"event\":1,\"method\":1,\"url\":\"https://dsp.example/bid/show?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f\"}]}}",
          "adomain": ["advertiser.example"],
          "cid": "11111111-1111-4111-8111-111111111111",
          "crid": "22222222-2222-4222-8222-222222222222",
          "mtype": 4
        }
      ],
      "seat": "33333333-3333-4333-8333-333333333333"
    }
  ],
  "cur": "USD"
}
```

`price` `1.2` CPM удерживает `0.0012` доллара.
