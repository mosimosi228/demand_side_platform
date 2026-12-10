# Pop

Аукцион формата url. Отдельного объекта показа нет: не `banner`, не `video`, не `native`. Креатив — переход на посадку. Общие таргеты — в [README](README.md). Пример — in-web. Для in-app замените `site` на `app` из [video.md](video.md).

У показа остаются цена, спот, схема ссылок и списки. Позиции, MIME и размеры тут не читаются.

## Запрос

```json
{
  "id": "req-pop-1",
  "imp": [
    {
      "id": "imp-1",
      "bidfloor": 0.3,
      "bidfloorcur": "USD",
      "secure": 1,
      "tagid": "spot-pop-1"
    }
  ],
  "site": {
    "id": "site-1",
    "name": "Publisher",
    "domain": "publisher.example",
    "page": "https://publisher.example/article",
    "keywords": "tools, utility",
    "kwarray": ["download"],
    "cat": ["IAB19"]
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

Таргеты те же, что у баннера: страна, ISP, оператор при сотовом соединении, ОС и версия, браузер и версия, тип устройства, модель, язык, IPv6, in-web. Площадка `site-1`, спот `spot-pop-1`, домен `publisher.example`, источник `ssp-42`, слова `tools`, `utility`, `download`.

## Ответ

`mtype` нет. `adm` — абсолютный `/bid/direct`: ручка сразу отвечает `302` на посадку и коммитит показ или клик по модели оплаты. `ext` несёт поведение вкладки и посадку креатива.

`tab_behavior`: `redirect_302` или `intermediate_page`.

```json
{
  "id": "req-pop-1",
  "seatbid": [
    {
      "bid": [
        {
          "id": "6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "impid": "imp-1",
          "price": 0.4,
          "nurl": "https://dsp.example/bid/win?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "lurl": "https://dsp.example/bid/loss?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "adm": "https://dsp.example/bid/direct?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "adomain": ["advertiser.example"],
          "cid": "11111111-1111-4111-8111-111111111111",
          "crid": "22222222-2222-4222-8222-222222222222",
          "ext": {
            "tab_behavior": "redirect_302",
            "target_url": "https://advertiser.example/land"
          }
        }
      ],
      "seat": "33333333-3333-4333-8333-333333333333"
    }
  ],
  "cur": "USD"
}
```

`price` `0.4` CPM удерживает `0.0004` доллара.
