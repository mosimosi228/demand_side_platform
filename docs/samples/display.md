# Баннер

Аукцион формата display. В показе обязателен `imp[0].banner`. Общие таргеты и списки описаны в [README](README.md). Этот пример — in-web: объект `site`, bundle нет. Для in-app замените `site` на `app` из [video.md](video.md) и уберите `site`.

`banner` сверяется с креативом, это не отдельный таргет кампании. `w`/`h` и каждый элемент `format` — допустимые размеры. `pos` сравнивается с позициями креатива; нет `pos` — позиция не режет. `mimes` режут картинку, если у креатива задан MIME. `btype` `2` запрещает картинку, `4` запрещает iframe. Оба вместе — баннер не подбирается.

## Запрос

```json
{
  "id": "req-display-1",
  "imp": [
    {
      "id": "imp-1",
      "bidfloor": 0.5,
      "bidfloorcur": "USD",
      "secure": 1,
      "tagid": "spot-1",
      "banner": {
        "w": 300,
        "h": 250,
        "format": [
          { "w": 300, "h": 250 },
          { "w": 320, "h": 50 }
        ],
        "pos": 1,
        "mimes": ["image/jpeg", "image/png", "image/gif"],
        "btype": []
      }
    }
  ],
  "site": {
    "id": "site-1",
    "name": "Publisher",
    "domain": "publisher.example",
    "page": "https://publisher.example/article",
    "ref": "https://news.example/",
    "keywords": "sport, football",
    "kwarray": ["live"],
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

`connectiontype` `6` — 4G, тип сети «мобильная», оператор `MTS` сохраняется. `device.ext.isp` — ISP `Rostelecom` в стране `USA`. `ipv6` задан, таргет IPv6 «да»; список IP берёт `device.ip`, потому что он заполнен первым. `sua` даёт браузер `Google Chrome` версии `131.0.6778.135`. Модель — `Google Pixel 8`. Тип устройства `4` — телефон. Площадка `site-1`, спот `spot-1`, домен `publisher.example`, источник `ssp-42`, слова `sport`, `football`, `live`.

## Ответ

`mtype` `1` — баннер. `adm` — клик `/bid/click`, картинка и пиксель показа `/bid/show`. `w` и `h` — размер креатива.

```json
{
  "id": "req-display-1",
  "seatbid": [
    {
      "bid": [
        {
          "id": "6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "impid": "imp-1",
          "price": 1.5,
          "nurl": "https://dsp.example/bid/win?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "lurl": "https://dsp.example/bid/loss?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "adm": "<a href=\"https://dsp.example/bid/click?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f\" target=\"_blank\" rel=\"noopener noreferrer\"><img src=\"https://dsp.example/media/banner.jpg\" width=\"300\" height=\"250\" alt=\"\" style=\"display:block;border:0;width:300px;height:250px;\"/></a><img src=\"https://dsp.example/bid/show?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f\" width=\"1\" height=\"1\" alt=\"\" style=\"display:none;border:0;\"/>",
          "adomain": ["advertiser.example"],
          "cid": "11111111-1111-4111-8111-111111111111",
          "crid": "22222222-2222-4222-8222-222222222222",
          "w": 300,
          "h": 250,
          "mtype": 1
        }
      ],
      "seat": "33333333-3333-4333-8333-333333333333"
    }
  ],
  "cur": "USD"
}
```

`price` `1.5` CPM удерживает `0.0015` доллара. `seat` — владелец кампании. `burl` нет.
