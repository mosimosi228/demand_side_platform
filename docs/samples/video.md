# Видео

Аукцион формата video. В показе обязателен `imp[0].video`. Общие таргеты — в [README](README.md). Этот пример — in-app: объект `app` и `bundle`. Для in-web замените `app` на `site` из [display.md](display.md) и уберите `app`. На in-web список bundle не применяется.

Поля `video` сверяются с настройками креатива, это не таргеты кампании. `mimes` должны пересечься с MIME креатива, если оба списка заданы. `minduration` и `maxduration` режут длительность. `linearity`: `1` linear, `2` non-linear; `0` или отсутствие не режет. `placement`: `1` in-stream, `2` in-banner, `3` in-article, `4` in-feed, `5` interstitial; `0` не режет. `startdelay` сравнивается точно, если поле есть: `0` pre-roll, отрицательное mid-roll, `-2` post-roll. `skip` `0` запрещает креатив со своим skip. `pos` — позиция, как у баннера.

## Запрос

```json
{
  "id": "req-video-1",
  "imp": [
    {
      "id": "imp-1",
      "bidfloor": 1.0,
      "bidfloorcur": "USD",
      "secure": 1,
      "tagid": "spot-video-1",
      "video": {
        "mimes": ["video/mp4", "video/webm"],
        "minduration": 5,
        "maxduration": 30,
        "w": 640,
        "h": 360,
        "pos": 7,
        "startdelay": 0,
        "linearity": 1,
        "placement": 1,
        "skip": 1,
        "protocols": [2, 3, 5, 6]
      }
    }
  ],
  "app": {
    "id": "app-1",
    "name": "Example App",
    "bundle": "com.publisher.example",
    "domain": "publisher.example",
    "storeurl": "https://play.google.com/store/apps/details?id=com.publisher.example",
    "keywords": "games, arcade",
    "kwarray": ["casual"],
    "cat": ["IAB9"]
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

Таргеты устройства те же, что у баннера: страна `USA`, ISP `Rostelecom`, оператор `MTS` при 4G, ОС Android 14, браузер Chrome `131.0.6778.135`, телефон, модель `Google Pixel 8`, язык `ru`, IPv6 «да». Площадка — `app.id` `app-1`, спот `spot-video-1`, домен `publisher.example`, bundle `com.publisher.example`, источник `ssp-42`, слова `games`, `arcade`, `casual`. In-app, потому что есть `app`. `protocols` в подбор не входят.

## Ответ

`mtype` `2`. `adm` — VAST 3.0. У своего файла это InLine: клик `/bid/click`, показ `/bid/show`, медиафайл. У чужого VAST-тега это Wrapper: показ в `Impression`, клик в `ClickTracking` на `/bid/track/click`.

```json
{
  "id": "req-video-1",
  "seatbid": [
    {
      "bid": [
        {
          "id": "6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "impid": "imp-1",
          "price": 2.0,
          "nurl": "https://dsp.example/bid/win?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "lurl": "https://dsp.example/bid/loss?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f",
          "adm": "<?xml version=\"1.0\" encoding=\"UTF-8\"?><VAST version=\"3.0\"><Ad id=\"22222222-2222-4222-8222-222222222222\"><InLine><AdSystem>DSP</AdSystem><AdTitle>22222222-2222-4222-8222-222222222222</AdTitle><Impression><![CDATA[https://dsp.example/bid/show?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f]]></Impression><Creatives><Creative><Linear><Duration>00:00:15</Duration><VideoClicks><ClickThrough><![CDATA[https://dsp.example/bid/click?id=6f1c2a40-9b2e-4d1a-8c77-0a1b2c3d4e5f]]></ClickThrough></VideoClicks><MediaFiles><MediaFile delivery=\"progressive\" type=\"video/mp4\" width=\"640\" height=\"360\"><![CDATA[https://dsp.example/media/clip.mp4]]></MediaFile></MediaFiles></Linear></Creative></Creatives></InLine></Ad></VAST>",
          "adomain": ["advertiser.example"],
          "cid": "11111111-1111-4111-8111-111111111111",
          "crid": "22222222-2222-4222-8222-222222222222",
          "w": 640,
          "h": 360,
          "mtype": 2
        }
      ],
      "seat": "33333333-3333-4333-8333-333333333333"
    }
  ],
  "cur": "USD"
}
```

`price` `2.0` CPM удерживает `0.002` доллара.
