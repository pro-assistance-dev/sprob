## v1.19.0 (02.12.2026) — feat(publish): общий пакет постинга в Telegram и ОК

> Публикация постов ленты во внешние каналы вынесена из проекта sred в общий
> пакет, чтобы не дублировать код в других проектах (запрос владельца).

- **`modules/publish`** — единый интерфейс `Publisher` (Configured/Reason/
  Publish/Edit) и тип `Post{Text, PhotoFiles}`.
- **`publish.Telegram`** — Bot API: текст/фото/медиагруппы (по 10), ретраи с
  backoff, `Edit` (editMessageCaption/editMessageText) для обновления
  изменённых постов.
- **`publish.OK`** — Одноклассники: `mediatopic.post` с `type=GROUP_THEME`,
  фото файлами через `photosV2` (`list:[{"id":token}]`), подпись запроса `sig`.
  ОК не умеет править пост — `Edit` возвращает `ErrEditUnsupported`.
- **`BuildText`** — общая сборка текста: HTML (TG) и plain (ОК). Упоминания ВК
  (`[club…|…]`, `[id…|…]`, `[url|…]`) → кликабельны в TG; ссылку на сам пост
  (`…/wall…`) в дубль НЕ ставим (`IsSelfPost`).
- **`PreparePhoto(s)`** — ресайз фото до 1280px (imaging, q82) перед аплоадом;
  оригиналы не трогаются.
- Зависимость: `github.com/disintegration/imaging v1.6.2`.

## v1.18.2 (02.12.2026) — chore(deps): security-патчи golang.org/x

> Патч-релиз зависимостей (функциональных изменений нет).

- `golang.org/x/crypto` 0.40 → 0.47, `x/net` 0.41 → 0.48,
 `x/text` 0.27 → 0.34 — исправления безопасности, совместимы с go 1.25.
- Потребители обновляются при следующем `bin/sprofsync`/повышении версии.

## v1.18.0 (20.11.2026) — feat(newsfeed): голые URL в ссылки, хештеги из текста

> Три замечания владельца по постам ВК (sred).

- **`SplitBareURLs`** — адреса, которые ВК отдаёт ГОЛЫМ текстом
 (`https://vk.ru/album-119823711_311911110`), становятся ссылками.
 ⚠️ ВК склеивает адрес со словом без пробела («…311911113Спасибо»): хвост
 отрезается по первому кириллическому символу, а слово остаётся в тексте.
- **`StripHashtags`** — хештеги удаляются: строка из одних тегов целиком,
 тег внутри фразы — заменой на пробел (слова не склеиваются).
 ⚠️ `#1` (номер дома) тегом НЕ считается: после `#` нужна буква.
- `VK.convert` применяет обе функции; сквозной тест `TestVK_RealPost_AllTextForms`
 проверяет их вместе на реальном тексте поста.

Тесты: +9. Всего в пакете — 36.

## v1.17.1 (20.11.2026) — fix(newsfeed): ВК-ссылки на статьи и плашки

> Дополнение к v1.17.0 по реальной ленте: в постах ВК встречаются ещё два
> формата, которых не было в тестах.

- **`[https://vk.ru/@slug|подпись]`** — ссылка на статью ВК: становится
 настоящей ссылкой с адресом.
- **`[Ссылка]` / `[Фото]` / `[Видео]`** — плашки ВК без адреса: убираются из
 текста (вели они некуда, а выглядели мусором: «[Ссылка] Студия…»).

Тесты: +2 (`TestSplitVKMentions_ArticleURL`, `TestSplitVKMentions_DropsBadge`).

## v1.17.0 (20.11.2026) — feat(newsfeed): все фото поста + ВК-упоминания в ссылки

> **Оба пункта — из живого поста `sred.nevekovka` (vk-2274), замечания владельца.**

**1. Все фотографии поста, а не одна.** `VK` собирал `bestPhoto` — ОДНУ лучшую
картинку. В посте vk-2274 их **семь**, а в блок попадала одна: галерею показывать
было нечем. Теперь — все вложения по порядку, одним блоком `BlockImage` (клиент
рисует сетку). Из каждой группы размеров по-прежнему берётся **крупнейший**.

**2. `[club123|Подпись]` → настоящая ссылка.** ВКонтакте пишет упоминания прямо
в тексте поста; в API это НЕ `<a>`, а строки вида
`[club204353467|СРЕДНЕВЕКОВКА —Фестиваль Фэнтези]`, `[id519984931|Марьяна Ерофеева]`.
На сайте выводились сырыми — со скобками и вертикальной чертой. В ленте
@srednevekovka их десятки (30 упоминаний своего клуба, 20+ имён).

| Новая функция | Что делает |
| --- | --- |
| `SplitVKMentions(text)` | текст + `[]Link` в порядке появления; скобки и id заменяются подписью |
| `VKProfileURL(owner)` | `club…`/`public…`/`event…`/`id…` → `vk.com/<owner>`, экранное имя → `vk.com/<имя>` |

⚠️ **Грабля:** подпись может содержать `|` («ЯрУльф | Огненное шоу») — режем по
`]`, а не по первой черте. Неизвестный owner (`[что-то|…]`) остаётся как есть:
адрес не выдумываем.

Тесты: `vklinks_test` (5), `vkphotos_test` (2) — на реальном тексте и реальной
структуре поста. Всего в пакете — 24.

## v1.16.0 (20.11.2026) — feat(newsfeed): источник ВКонтакте (`wall.get`)

> **ЗАЧЕМ.** `sred` тянет ленту из ВК третьей копией парсинга (после ferma и
> darbore). Интерфейс модуля уже был готов (у каждого источника метод `Posts()`),
> не хватало реализации.

**Что нового:**

| Тип/поле | Что делает |
|---|---|
| `VK.Posts()` | `wall.get` с `filter=owner` и `v=5.199`: только посты группы, без репостов |
| фото | берётся **самый крупный** размер (лестница s/m/x/y/z/w), а не первый |
| ссылки | вложение-ссылка → `BlockLink` (видимая подпись + адрес) |
| видео | `BlockVideo` с готовым `player`-URL для iframe |
| реклама/закреп | отфильтрованы: закреп висел бы сверху в каждом синке, реклама — не контент |
| дата | из `date` (Unix) поста, а не «сейчас» |

**⚠️ Грабля ВК:** ошибки приходят В ТЕЛЕ ответа (`{"error":{...}}`), а не кодом
HTTP — `200 OK` с `access_token is invalid` нормален. Проверяем явно.

**⚠️ `filter=owner` обязателен:** без него в ленту попадают репосты чужих
текстов — на сайте это выглядит плагиатом (проверено в sred).

**Не входит:** статьи ВК (`vk.ru/@slug`) — API их не отдаёт вовсе, они
синхронизируются отдельно через рендерер (`sred/vkarticles`).

Тесты: `TestVK_Posts` (форма ответа, фильтры, размеры фото, ссылки, видео,
дата), `TestVK_NotConfigured`. Всего в пакете — 17.

## v1.15.1 (20.11.2026) — feat(modules/newsfeed): общий транспорт ленты новостей

> **ЗАЧЕМ.** Парсинг ленты был написан ДВАЖДЫ — `ferma/server/news` (6 файлов,
> 574 стр.) и `darbore/server/news` (7 файлов, 980 стр.), при одинаковых
> источниках и библиотеках; `sred` ходит в ВК третьей копией. Копии разошлись:
> фикс обрыва RSSHub (29.10) жил только в darbore. См. `TECH_DEBT` **О33**.

**Что нового:** `modules/newsfeed` — ИСТОЧНИК → СТРУКТУРА поста (без БД и моделей:
автопубликация, комментарии и схема остаются в проектах).

| Тип/функция | Что делает |
|---|---|
| `Post`, `Block`, `Link` | пост как СТРУКТУРА, а не плоская строка: `text/link/image/video/quote/list` |
| `ParseHTML` | HTML → блоки через `x/net/html` (регулярки рвутся на `<a><b>…</b></a>`) |
| `Telegram` | RSSHub + `t.me/s/` с fallback и **настоящей датой** поста |
| `Fetch` | `Get` (окно тишины на тело) + `GetComplete` (повтор при пустом/обрезанном) |
| `VideoEmbed` | YouTube / VK / Rutube → адрес для iframe; telesco.pe → «только ссылка» |
| `GroupGallery` | подряд идущие `<img>` → одна галерея (медиагруппа Telegram) |
| `CleanArtifacts` | «Video is too big» (заглушка RSSHub) — ДО снятия тегов |

**Главное по эффекту:** ссылки больше не теряются. Раньше от
`<a href="https://music.yandex.ru/…">Яндекс Музыка</a>` оставалась подпись —
на сайте её нельзя было нажать (проверено на живой ленте: 19 ссылок в одном посте).

**⚠️ Грабля `x/net/html`:** `ParseFragment` падает в ноль узлов, если у контекста
не согласованы `Data` и `DataAtom` (`inconsistent Node`). Контекст должен быть
`&xhtml.Node{Type: ElementNode, DataAtom: atom.Body, Data: "body"}`.

**Грабля RSSHub (замер с прод-контейнера):** отвечает нестабильно — 0 байт,
затем 55297. Без повтора синк молча терял цикл; отсюда `GetComplete`.

Тесты: 15 (`html_test`, `media_test`, `feed_test`, `retry_test`), включая прогон
реальной выгрузки канала.

**Миграция потребителя:** `go get github.com/pro-assistance-dev/sprob@v1.15.1`.
Первый потребитель — darbore (`news/fetch.go` 278 → 127 стр., блоки в `news.blocks`).

## v1.14.5 (15.11.2026) — fix(audit): создание/удаление без перечисления полей, без id в имени

> ЗАЧЕМ. Владелец: «очень неинтуитивные сообщения журнала — зачастую непонятно,
> что произошло и что изменилось». Разбор живого журнала hr показал четыре
> конкретные проблемы:
>
> | В журнале было | Почему | Стало |
> |---|---|---|
> | `Contact: — → {"description":"","emails":[…]} +22 ещё` | вложенный объект связи печатался JSON'ом | «ссылка» или ФИО/название связи (`nestedLabel`) |
> | `Должность сотрудника · 2c07689a-…` | у `worker-positions` имя = `id::text` | «Прикот Галина Михайловна · Буфетчик» |
> | `Документ сотрудника` без имени | имя = `code`, а код у документа пуст | название типа документа |
> | `Создание file-infos` | нет подписи сущности в словаре проекта | «Файл» (и ещё 18 подписей) |
>
> Тесты: `TestNestedLabel`, `TestHumanValueNestedNotJSON`, `TestOperationFor`.
>
> В ЭТОМ ЖЕ РЕЛИЗЕ:
> - **Создание/удаление без перечисления полей.** `deltaForOperation`:
>   `create` и откат → пустая дельта, `delete` → `buildDeleted` (что было, без
>   `id` и служебных полей), `update` → дельта полей. Раньше у создания
>   ка��дое поле выглядело как «— → значение» («Id: — → a1b2…, Contact: — →
>   {…}»), и запись была нечитаемой. ⚠️ `BuildDelta(old, "")` для удаления не
>   работает: все поля «есть в до, нет в после» считаются нетронутыми.
> - **`objectTitle` отбрасывает UUID** (`looksLikeUUID`): если выражение имени
>   вернуло id, подпись пустая — в журнале uuid не появляется ни в каком виде.
> - **`PTable.rowsNumber`** — число строк для списков БЕЗ стора. У журнала нет
>   `store.Count`, подвал показывал «1-0 из 0», и пагинации не было.
> - **`PTable` `@request` передаёт `{pagination}`** — потребитель узнаёт, какую
>   страницу и размер просят (до этого события без аргументов не хватало, и
>   страницы рисовали СВОЮ пагинацию).
>
> Тесты: `TestDeltaForOperation`, `TestCreateAndUpdateReadableOnRealData`,
> `TestLooksLikeUUID`.

## v1.14.4 (15.11.2026) — fix(audit): массовые POST-операции больше не «Создание»

> ЗАЧЕМ. Операция в журнале определялась ТОЛЬКО по HTTP-методу: любой `POST`
> писался как `create`. Массовое увольнение в hr
> (`POST /api/worker-positions/dismiss`) попадало в журнал «Создание» с телом
> запроса в `new_value` — выглядело так, будто операция СОЗДАЛА ставки (а
> откат журнала пытался бы удалить объект, которого нет).
>
> Теперь `operationFor` смотрит на ПОСЛЕДНИЙ сегмент пути
> (`dismiss`/`bulk-accept`/`accept`/`revert`/`restore`) и на `id` в теле:
> действие над набором пишется как `update` (объект не появился — он
> изменился). Обычный `POST /api/<entity>` без `id` остаётся `create`.
> Тест: `TestOperationFor` (`handlers/audit/operation_test.go`).

## v1.12.8 (07.11.2026) — fix(options): полный справочник не режется лимитом поиска (50)

> ЗАЧЕМ. `/options/<label>/<value>` без `?query=` отдавал ровно 50 записей —
> тот же `SearchLimitDefault`, что и у поиска. У отделов hr ~143 записи, и в
> фильтре «Отдел» выбрать «ЦСО», «Диспетчерскую», «Оперблок» было НЕЛЬЗЯ
> (07.11). Теперь полный справочник — `OptionsLimitDefault = 500`, поиск
> остался 50 (`SearchLimitDefault`). Тест:
> `TestRepository_Options_NotCappedAtSearchLimit`.

## v1.12.7 (07.11.2026) — fix(ftsp): OR-группа + обычный фильтр склеивались без `AND` (500)

> ЗАЧЕМ. Поиск «иванов» вместе с флажком «Без email» в hr отдавал **500**
> (`syntax error at or near "("`, SQLSTATE 42601): `WhereGroup` у bun после уже
> добавленного условия клеит группу БЕЗ `AND` — `WHERE (A)((B OR C))`.
> Теперь OR-группа собирается ОДНИМ фрагментом `(B OR C)` и добавляется через
> `query.Where` (он сам ставит `AND`). Тест: `TestORGroup_AndWithPlainFilter`
> (на прежнем коде красный).

## v1.12.6 (07.11.2026) — fix(db): пул соединений продлевается (i/o timeout после рестарта БД)

> ЗАЧЕМ. После перезапуска БД (или её контейнера) пул `database/sql` держал
> «мёртвые» сокеты, и запросы падали `read tcp …:5432: i/o timeout` → 500 у
> клиента. Найдено 07.11 в hr: список работников пустел (`/api/workers/ftsp` —
> 500 через 10 с), причём `database/sql` не настраивался вообще: ни лимита
> соединений, ни срока жизни.
>
> ⚠️ Симптом общий для всех проектов: любой сервис после рестарта БД «ломается
> до перезапуска сервера», и в логе — `i/o timeout` к `:5432`.

- **`helpers/db/main.go`**: `SetConnMaxLifetime(30m)`, `SetConnMaxIdleTime(5m)`,
  `SetMaxIdleConns(10)`, `SetMaxOpenConns(50)`. Пул сам переподключается.
- ⚠️ **Проектам — поднять sprob и перезапустить серверы** (пока не подняли,
  лечится `docker restart <svc>-db && docker restart <svc>-server`).

## v1.12.5 (07.11.2026) — fix(ftsp): join-фильтры не применялись («выбрал отдел — пустой список»)

> ЗАЧЕМ. В списке работников (hr) фильтры «Отдел», «Должность», «Группа»,
> «Категория» молча не работали: пункт выбираешь — приходят ВСЕ 2250 строк,
> а отдел без должностей даёт пустоту. Снаружи это выглядело как поломка UI.
>
> Причина. Join-фильтр (`type: join`, `joinTableModel`) собирал `JOIN`
> по схеме, но условие по значению не попадало в SQL: `constructJoinV3` ждал
> колонку в `JoinIn`, её заполнял `mergeJoins` — и заполнял ОШИБОЧНО:
> `JoinIn = []string{Col}`, хотя `JoinIn` — это метаданные модели, а не
> фильтр. Сверх того `mergeJoins` склеивал ВТОРОЙ фильтр по той же таблице в
> первый, теряя его `Col` (отдел ≠ должность).

- **`helpers/sql/filter/FilterModel.go`**: `constructJoinV3` строит условие по
  `Col` присоединяемой модели (уходит в `JOIN ON`, а не в `WHERE` — иначе
  фильтр по одной позиции выкидывал бы работника и требовал DISTINCT).
  Резолв FK: has-many (`<join>.<model>Id`) или belongs-to
  (`<model>.<join>Id`) — через `GetField`, без паники `GetColName`.
  Второй фильтр той же таблицы `JOIN` не повторяет (`FilterModel.Joined`).
- **`helpers/sql/filter/Filter.go`**: `mergeJoins` больше ничего не склеивает
  и не пишет `JoinIn`; признак `Joined` проставляется на запрос (иначе
  «залипал» бы на модели: сортировка прогоняет запрос дважды).
- **`helpers/sql/ftsp.go`**: `Validate` проверяет, что связь есть в схеме —
  400 вместо битого SQL `workers. = …`.
- **`helpers/sql/paginator/Pagination.go`**: `Offset` больше не переприсваивает
  `query` (ничего не ломал, но лишняя копия).
- Тесты: `JoinFilter_test.go` — значение в SQL, два фильтра → один JOIN,
  belongs-to по FK модели.

⚠️ **Проектам нужно поднять sprob и `bin/devrefresh <svc>`** (rdkb/hr — образ
с новой версией; dev-клиенты — сброс кэша).

## v1.12.4 (29.10.2026) — fix(access): ложный 403 на m2m-полях при сохранении (hazardFactors, soutClasses)

> ЗАЧЕМ. Роль без права W на m2m-поля не могла сохранить помещение вообще:
> `PUT /api/rooms/<id>` отвечал **403 «нет права записи на поля:
> hazardFactors,soutClasses»**, даже если связи не менялись (у помещения их
> просто не было). С виду — «сломан интерфейс обрисовки плана», а на деле
> клиент присылал весь объект (как sprof `Update`), и `hazardFactors: []`
> считался изменением.
>
> Причина. m2m-связи перечислены в `Entity.Fields` (их надо проверять на
> запись), но физически лежат в join-таблицах (`room_hazard_factors`,
> `room_sout_classes`), а не в колонках `rooms`. `fetchOldRow` делает
> `SELECT * FROM rooms`, поэтому таких полей в oldRow **нет никогда**, и
> `fieldChanged` на ветке `!ok → return true` («поля нет в строке — считаем
> изменённым») всегда отвечал «изменилось».

- **`modules/access/registry.go`**: у `Entity` появилось поле
  `M2M map[string]M2MRelation` (`Table`/`OwnerColumn`/`ValueColumn`) — реестр
  проекта описывает join-таблицу связи, чтобы движок мог прочитать «как было».
- **`modules/access/audit.go`**: `fetchOldM2M` читает текущие id связи из
  join-таблицы; nil = «прочитать не удалось» (не равно «не менялось»).
- **`modules/access/middleware.go`**: для m2m-полей PUT сравнивает **наборы**
  id (`m2mChanged`, порядок не важен), а не строку БД. POST проверяет право
  как раньше (сравнивать не с чем). Обычные поля — прежняя логика.
- Тесты: `TestAccessControlEnforcePutUnchangedM2MAllowed` (было 403 → 200),
  `...ChangedM2MDenied403` (защита не ослабла), `...ChangedM2MAllowedForOwner`
  (владелец W пишет). Проверено: без правки первый тест краснеет с боевым
  текстом ошибки.

⚠️ **Проектам нужно передать `M2M` в реестре** (rdkb/map:
`registry/entities.go`, rooms → hazardFactors/soutClasses). Без этого
поведение прежнее (ложный 403).

## v1.12.3 (27.10.2026) — fix(ftsp): LIKE-фильтры не применялись (таблица в выражении)

> ЗАЧЕМ. Фильтры по тексту молча игнорировались: `/positions/ftsp` и
> `/document-types/ftsp` в hr отдавали ВСЕ строки при любом поиске
> (`value1=zzzz` → те же 225 и 50). Снаружи это выглядело как «фильтр не
> работает», а не как ошибка — 200 и полный список.

- **`helpers/sql/filter/FilterModel.go`**: колонка в `lower(regexp_replace(...))`
  передавалась одним `bun.Ident` внутри выражения — bun резолвит таблицу только
  для одиночного идентификатора, в тексте вокруг `?` точка остаётся текстом.
  Теперь имя колонки вставляется через `likeColFrag`/`safeIdent` (только
  `table.col` из схемы модели, белый список символов); оператор и значение —
  по-прежнему параметры.
- Тесты: `TestConstructWhere_LikeAppliesFilter` (фильтр обязан попасть в SQL),
  `TestSafeIdent` (имя с `;`, `)`, точками и т.п. не проходит).

## v1.12.2 (26.10.2026) — fix(fileinfos): повторная обрезка фото ломала файл

> ЗАЧЕМ. Пользователь обрезал уже загруженное фото второй раз — и фото
> «пропадало»: в БД оставался путь, а файла по нему не было (`GET /api/static/…`
> → **404**). На dev воспроизведено: после кропа `file_system_path` =
> `4fd255d3-…`, а на диске лежит `6fecf179-…`.
>
> Причина: `Handler.Update` (в отличие от `Create`) НЕ вызывал
> `FilesService.Upload`. Клиент присылал новый blob и новый `file_system_path`
> из `FileInfo.setFile`, запись в БД обновлялась — а байты на диск не писались.
> Плюс старый файл не удалялся, т.е. каждая обрезка копила мусор.

- **`handlers/fileinfos/handler.go`**: `Update` теперь грузит файл
  (`h.f.Upload`), как и `Create`.
- **`handlers/fileinfos/filesService.go`**: `PreviousPath` — прежний путь
  читается из БД ДО загрузки (клиент присылает уже новый, из тела его не
  узнать). `RemoveIfReplaced` удаляет прежний файл ПОСЛЕ успешного сохранения.
- ⚠️ Правка БЕЗ файла и с пустым `fileSystemPath` в теле (клиенты шлют `""`,
  когда поля нет) путь в БД не затирает и файл не удаляет.
- **`helpers/uploader`**: метод `Remove` (в интерфейсе `Uploader`) — удаление
  ранее загруженного файла по относительному пути.
- **`handlers/fileinfos/service.go`**: убран отладочный `fmt.Println(item, item)`,
  который печатал каждую запись в лог сервера.
- Тесты: `filesService_test.go`, `handler_update_test.go` (sqlite через testkit),
  `handler_test.go` — в т.ч. кейсы «перезапись пишет файл и убирает старый»,
  «пустой путь в теле не ломает фото», «Update обязан звать Upload».

## v1.12.2 (25.10.2026) — fix(links): сервис links не стартовал (дубль POST-роута)

> ЗАЧЕМ. Коммит v1.12.1 добавил `group.POST("", handler.CreateEntry)` в
> `/api/link-registry`, а ниже `baseR.InitR` вешает свой Create на ТОТ ЖЕ путь.
> gin падает на регистрации: `panic: handlers are already registered for path
> '/api/link-registry'` — процесс умирал в цикле, весь сервис links отдавал 502
> (включая `/api/health` и публичные `/r/<code>`).

- **`modules/links/router.go`**: свой `POST ""` убран; `baseR.InitR[models.Link]`
  монтируется с нашим handler'ом (`baseR.WithHandler(handler)`) — дубля пути нет.
- **`modules/links/handlers/links/handler.go`**: `Handler` реализует IHandler
  baseR (`GetAll/Get/Update/Delete/FTSP/Options` — делегируют в
  `basehandler.NewH[Link]`), а `Create` идёт через `InsertGenerated`. Без этого
  baseR-Create вставлял через `bun.NewInsert().Model`, а `link_code` у модели
  `scanonly` → Postgres: `null value in column "link_code" ... violates not-null`
  (проверено на dev: POST /api/link-registry → 500/23502).
- Доменный `Create(ctx, *Link)` переименован в `CreateEntryPoint` (не конфликтует
  с gin-обработчиком `Create(c)`).

## v1.12.1 (19.10.2026) — fix: загрузка файлов (галерея food) + пустой код ссылки

> ЗАЧЕМ. Два прод-бага одного дня. (1) Загрузка фото (галерея диет food) падала
> 500; (2) `POST /api/link-registry` создавал ссылку с ПУСТЫМ кодом — наклейка `//r/`.

- **`helpers/uploader`**: `os.PathSeparator + dirsToFile` приклеивал `/` к уже
  абсолютному пути → `//app/...`; на Linux `//` = корень контейнера, `mkdir`
  уходил в `/` и падал `permission denied` (на проде — `mkdir //rdkb`).
- **`config`**: дефолт `UPLOAD_PATH` больше не клеит `ROOT` (`ROOT=/rdkb/` давал
  `//rdkb/food/server/static`): `UPLOAD_DIR`/`UPLOAD_PATH`/`STATIC_DIR`/`APP_DIR`
  из env, иначе `/app/<sub>` (Linux) или `<ROOT>/<NAME>/server/<sub>`.
- **`models.FileInfo`**: `item_id`/`item_one_id` → `json:",omitempty"` (сервер
  отдавал объект `{UUID,Valid}`, клиент отправлял его обратно); `UnmarshalJSON` принимает
  пустую строку как NULL — раньше `uuid.NullUUID` падал на первом `""` и терялся
  ВЕСЬ остаток тела (включая `id` файла).
- **`helpers/http.GetForm`**: `id` файла подставляется из ключа multipart, если
  в JSON его нет (сервер ищет файл по `form.id`); битое тело — 400, а не 500.
- **`modules/links`**: `Link.Code` — `scanonly` + единая вставка `InsertGenerated`
  (код генерит SQL): авто-CRUD писал пустой `link_code`. Свой `POST /api/link-registry`
  (`CreateEntry`) вместо baseR-хендлера.

## v1.11.0 (09.10.2026) — feat(survey): привязка публикаций к сущностям экосистемы

> ЗАЧЕМ. Формы регистрации/опроса должны создаваться НЕ вручную, а от сущности
> (portal: событие; rdkb: работник, инцидент, …): «дать форму регистрации на
> событие» в один вызов. Модуль survey не знает моделей проектов — связь обезличенная.

- **`Publication.TargetType`/`TargetID`** — полиморфная привязка (миграция
  `20261009190000_publication_target`, индекс по паре).
- **`GET /api/publications/by-target/:type/:id`** — публикации сущности (из
  события получить его формы).
- **`POST /api/publications/for-target`** — создать/получить форму сущности
  (идемпотентно): собирает форму по спецификации полей + публикацию (published,
  anonym) + связь; `value_types` резолвятся по имени.

## v1.10.0 (09.10.2026) — feat(notify): in-app канал («входящие») + read API

> ЗАЧЕМ. Четвёртый канал уведомлений — «в приложении»: колокольчик/бейдж с
> непрочитанными. В отличие от email/telegram/webhook — хранится до прочтения.

- **Таблица `notify_inbox`** (миграция `20261009180000`): `user_id`/`group`,
  `title`/`body`/`url`, `read_at`, связь с правилом/событием.
- **Канал `inapp`** — пишет строку в `notify_inbox` для получателя
  (`role`/`field`-цели резолвятся как обычно). Ничего не отправляет наружу.
- **API** (монтируется `InitRoutes`): `GET /api/notify-inbox[?group=…]`
  (список + `unread`), `POST /api/notify-inbox/:id/read`, `POST .../read-all`.

## v1.9.3 (09.10.2026) — fix(notify): header/footer только для .gohtml-шаблонов

- Общие `_header.html`/`_footer.html` подмешиваются только к `.gohtml`; прочие
  файловые шаблоны (телеграм-текст `*.tg.txt`) рендерятся в одиночку.

## v1.9.2 (09.10.2026) — fix(notify): файловые шаблоны получают богатый Data как корень

- `@file:`-шаблоны рендерятся с `Event.Data` в качестве КОРНЯ (проектные
  gohtml написаны под конкретный объект: `{{.Email}}`, `{{.Number}}`), а не
  под плоскую карту. Нет `Data` — корнем остаётся плоский снапшот.

## v1.9.1 (09.10.2026) — feat(notify): динамические получатели из события

- Тип получателя `field` — адрес берётся из поля события (`Payload["email"]`):
  правило шлёт на адрес, известный только в момент события (email подписчика,
  клиента заказа), без хардкода и без Resolver.

## v1.9.0 (09.10.2026) — feat(notify): webhook-канал, богатые шаблоны, богатый payload

> ЗАЧЕМ. Чтобы перевести на общее ядро доменные письма проектов (ferma):
> нужны HTML-шаблоны из файлов и полный объект сущности, а не только снапшот.

- **Канал `webhook`** — POST JSON события на URL + HMAC-SHA256 (`X-Signature`,
  секрет из `Rule.Meta["secret"]`); перенесено из вебхуков опросника.
- **`Event.Data`** — богатый объект для шаблонов (`{{.data.Field}}`), в дополнение
  к плоскому снапшоту (`{{.status}}`). `Notifier.PublishData(...)`.
- **Шаблоны из файлов**: `Rule.Body = "@file:email/order_new.gohtml"` рендерится из
  `TEMPLATES_PATH` с общими `_header.html`/`_footer.html`.

## v1.8.1 (09.10.2026) — fix(notify): id в снапшоте события, created_at, атомарный claim

- Снапшот события (`basehandler.eventPayload`) включает `id` — шаблоны
  `{{.id}}` теперь рендерятся.
- `notify_rules`/`notify_logs.created_at` — `default now()` (было нулевое время).
- Outbox-воркер «забирает» сообщение атомарно (`claim`) — исключён двойная отправка
  при пересечении тиков/инстансов.

## v1.8.0 (09.10.2026) — feat(notify): общая событийная система уведомлений (email + telegram)

> ЗАЧЕМ. Уведомления «при создании/изменении/удалении — письмо/telegram ряду
> получателей» разъезжались по проектам (ferma — email-outbox + telegram,
> survey — свои доменные уведомления). Сделано ОДНО ядро в библиотеке.

- **`sprob/notify`** — событийная шина: `Event{Entity, Action, Payload}` +
  `Notifier.Publish`. Правила живут в БД (`notify_rules`/`notify_targets`/
  `notify_conds`), матчатся по `event` («order.created», `order.*`, `*.*`) и
  условиям (AND, операторы как у форм).
- **Каналы** за общим интерфейсом `channels.Channel`: `email` (helper.Email),
  `telegram` (Bot API, chat_id из адреса/`TELEGRAM_NOTIFY_CHAT_ID`/по @username).
  Ненастроенный канал — тихий skip (dev без токена).
- **Outbox** (`notify_outbox`) с ретраями/backoff (1→16 мин, 6 попыток) +
  журнал `notify_logs`; отправка — воркером (не блокирует запрос).
- **Шаблоны**: `{{.entity}}`, `{{.action}}`, `{{.status}}`, … — из снапшота события.
- Авто-эмиссия событий из авто-CRUD (`baseR`): `helper.EventPublisher` +
  `basehandler` шлёт `created/updated/deleted` для любой модели без ручных хуков.
- Монтируется ПОТРЕБИТЕЛЕМ: миграции `notify/migrations.Init()`,
  `h.SetNotify(notify.New(h))`, `notify.InitRoutes(api, h)`.

## v1.7.0 (09.10.2026) — feat(forms): изображения (шапка формы и картинка вопроса)

> ЗАЧЕМ. Опроснику нужны картинки: шапка (логотип/баннер) и иллюстрация
> к отдельному вопросу (напр. схема, фото).

- `forms/models.Form.ImageURL` и `forms/models.Field.ImageURL`
  (колонки `forms.image_url`, `fields.image_url`; миграция
  `20261009120000_form_field_images`). Хранится путь `/api/static/...` из
  `file_infos` — сами файлы грузятся штатным `/api/file-infos`.
- Публичный рантайм опросника отдаёт оба поля как есть (модель селектится
  целиком) — картинки видны респонденту без доработок потребителя.

## v1.6.2 (06.10.2026) — fix(logger): уровень и срок хранения логов из окружения

> ЗАЧЕМ. Корень ENOSPC 05.10 (rdkb: переполнение диска → автооткат деплоя).
> `helpers/logger` жёстко ставил `DebugLevel` → каждая SQL-операция в лог
> (~65 МБ/ч на сервис); `WithMaxAge(7 дней)` давал ~11 ГБ на сервис.

- `LOG_LEVEL` (деф. `info`) — было хардкод `logrus.DebugLevel`.
- `LOG_MAX_AGE_DAYS` (деф. `3`) — было хардкод 7 дней.
- Правка продублирована в 8 копиях `*/server/loggerhelper` (rdkb ×5, portal,
  pros, ferma): копии разъехались с библиотекой; долг — убрать копии (Т8).

## v1.5.3 (06.10.2026) — fix(helper): старт на ЧИСТОЙ БД + Debug SQL-логи выключены

> ЗАЧЕМ. Новый сервис — новая БД — сервис уходил в restart-loop и не поднимался.

- `helper.Run` → `updateDB` вызывает `migrator.Init()` перед `Migrate()`: bun не
  создаёт `bun_migrations` сам, и `Migrate()` падал 42P01 «relation bun_migrations
  does not exist» на пустой БД (ручной `-mode=migrate` это скрывал — его путь
  зовёт `initMigration`).
- SQL-хук в `helper.Run` писал КАЖДЫЙ запрос (`QueryLevel: DebugLevel`) —
  источник раздутых логов и ENOSPC. Переведён на `InfoLevel` (ошибки — ErrorLevel).

## v1.5.2 (04.10.2026) — fix(ftsp): JSON-тело и Abort мидлвара

> ЗАЧЕМ. `POST /api/<entity>/ftsp` с JSON-телом отвечал 500
> «request Content-Type isn't multipart/form-data» (напр. survey `/notification-logs/ftsp`).

- `FTSPQuery.FromForm` принимает **application/json** (тело напрямую), не только
  multipart с полем `form`.
- Мидлвар `InjectFTSP` вызывает `c.Abort()` при ошибке — раньше без него хендлер
  писал ВТОРОЕ тело («Headers were already written»), и ответ был невалидной
  слейкой 500-текста и данных.

## v1.5.1 (04.10.2026) — feat(forms): статус формы (черновик/опубликована)

> ЗАЧЕМ. Форме нужен собственный статус — черновик или опубликована
> (отдельно от статуса публикации).

- `forms/models.Form.Status` (`draft`/`published`) + константы
  `StatusDraft`/`StatusPublished`.
- Миграция `20261004150000_form_status` (`alter table forms add status`).

## v1.5.0 (04.10.2026) — feat(forms): условия показа вопросов (field_rules)

> ЗАЧЕМ. В конструкторе форм (survey) нужны ветвления: «покажи вопрос Б,
> только если на вопрос А ответили X». Раньше дерево формы такого не знало.

- Модель `forms/models.FieldRule`: `field_id` (показываемый вопрос),
  `depends_on_field_id`/`depends_on_field_code` (вопрос-условие), `operator`
  (`equals`/`notEquals`/`contains`/`notContains`/`answered`/`notAnswered`/
  `greater`/`less`), `value`. Несколько правил поля — AND.
- `Field.FieldRules` (has-many) + `SetIDForChildren` проставляет id правилам.
- Сохранение/удаление дерева формы включает `field_rules`
  (`insertChildren`/`deleteChildren`); `GetAll`/`Get` грузят правила.
- Миграция `20261004120000_field_rules`.

## v1.4.9 (03.10.2026) — feat(sql): OR-группы в FTSP-фильтрах

> ЗАЧЕМ. Нужно «поиск одним полем по нескольким колонкам» (ФИО ИЛИ код
> сотрудника). Раньше все фильтры соединялись только через AND — OR не было.

- `filter.FilterModel.Group` (JSON `group`): фильтры с ОДИНАКОВЫМ ненулевым
  `group` объединяются через `OR` (в одной скобке); между группами и остальными
  — `AND`. `group=0` (дефолт) — прежнее поведение.
- Рефактор: `constructWhere` → `whereFragment()` (возвращает `schema.QueryWithArgs`),
  чтобы один фрагмент можно было положить как в `Where`, так и в `WhereGroup`.
- Тест: `TestCreateFilter_OrGroup` (OR внутри группы, AND между).

## v1.4.8 (03.10.2026) — fix(sql): LIKE-фильтр ломался на колонке с таблицей (42P01)

> ЗАЧЕМ. В hr «поиск по ФИО», в portal «поиск по названию новости» отдавали
> 500: `missing FROM-clause entry for table "lower(regexp_replace(news"`
> (SQLSTATE=42P01).

- `filter.FilterModel.constructWhere` собирал выражение
  `lower(regexp_replace(<table>.<col>, ...))` и отдавал его через
  `schema.UnsafeIdent`. Bun видит ТОЧКУ внутри выражения и разбирает его как
  `таблица.колонка` — в SQL уезжал алиас `lower(regexp_replace(news`, Postgres
  отвечал 42P01.
- Теперь колонка передаётся ОТДЕЛЬНЫМ `?` с `bun.Ident`: точка попадает только
  в `Ident`, где bun корректно квотит `"news"."title"`.
- Тест-регрессия: `TestConstructWhere_LikeQuotesDottedColumn` (падает на старом
  коде, проходит на новом).

## v1.4.8 — fix(search): SQL-инъекция через строку поиска

- `handlers/search.Repository.Search` склеивал `searchModel.Query` (ввод
  пользователя) прямо в SQL (`'%' + Query + '%'`) — апостроф ломал запрос, а
  подстановка могла выполнить произвольный SQL. Значения поиска теперь уходят
  ПАРАМЕТРАМИ (`?`), как в остальных фильтрах.

## v1.4.5 (02.10.2026) — refactor: чистка кода (lint 8 → 0)

> ЗАЧЕМ. Изначальная задача «чисти код»: в библиотеке накопились мёртвые пакеты,
> закомментированные легаси-блоки и замечания линтера.

- Удалён мёртвый пакет `helpers/sql/tree/mocks` (584 строки; ссылался только
  закомментированный импорт в тесте).
- Вырезаны закомментированные легаси-блоки: `FilterModel` (join-v1), `treemodel`
  (`parseJSONToTreeModel`), `SearchGroup`, `helpers/project/schema`, `templater`,
  `db/actions`, `middleware.CheckPermission`.
- Убраны неиспользуемые параметры/результаты: `renderField(s, f)` → `renderField(f)`,
  `parseIntDefault(...) (int, bool)` → `int`, тест-хелпер `newJWKSServer(t, kid, …)`
  → `newJWKSServer(t, …)`; промотированные поля `key.PublicKey.N` → `key.N`.
- Устаревший `parser.ParseDir`/`ast.Package` в `codegen` заменён на
  `parser.ParseFile` + группировку файлов по имени пакета (Go 1.25).
  Проверено на rdkb/map: генератор дал 56 TS-классов, diff к закоммиченным — пустой.
- Итог: `golangci-lint run ./...` — **0 issues**; `go vet`/`go test ./...` — зелёные.

## v1.4.4 (02.10.2026) — fix(email): письма-рассылки больше не уходят в спам

> ЗАЧЕМ. На pros часть писем последней рассылки попала в спам. Разбор
> `helpers/email`: письмо собиралось без обязательных для массовой рассылки
> заголовков, а тема с кириллицей шла в заголовке СЫРОЙ.

- Добавлены заголовки `Date`, `Message-ID`, `List-Unsubscribe`,
  `List-Unsubscribe-Post` (one-click). Gmail/Yandex требуют их для bulk-почты:
  без `Date`/`Message-ID` и с одной ссылкой «отписаться» в теле письмо почти
  гарантированно уходит в спам/промо.
- **Тема кодируется RFC 2047** (`mime.QEncoding`) — раньше кириллица в `Subject`
  шла буквально (кракозябры у части клиентов + спам-признак).
- `From` — с отображаемым именем («АНО «Просодействие» <addr>»), а не голый
  punycode-адрес.
- Заголовки собираются в детерминированном порядке (раньше — итерация по map,
  порядок случаен).
- Удалён мёртвый `(*request).ToBytes` (ручная сборка multipart/base64) — не
  использовался нигде; сборка вложений — через `mime/multipart`.
- Тесты: `main_test.go` — наличие анти-спам заголовков, кодирование темы,
  стабильный порядок.

## v1.4.3 (28.09.2026) — fix(http): невалидный/истёкший токен → 401, а не 500

> ЗАЧЕМ. Заведено на pros: в логах `Error #01: Token is expired` /
> `signature is invalid` отдавались как **HTTP 500**, хотя это ошибка клиента.
>
> Причина: `HandleError` сравнивал строку ТОЧНО (`== "Token is expired"`), а jwt-go
> оборачивает ошибку в `*jwt.ValidationError` и добавляет длительность:
> «`Token is expired by 1h2m3s`» — не совпадало НИКОГДА. Так же пролетали
> «`signature is invalid`», «`token is unverifiable`» и др.

- `IsAuthError(err)` — классификация: сначала типизированно (`errors.As` по
  `*jwt.ValidationError` — надёжно, не зависит от текста: пробивает и обёртки),
  затем текстовая страховка по списку фрагментов (регистронезависимо).
- `StatusForError(err)` — 401 для ошибок токена, 500 для остального.
- `HandleError` использует их вместо точного сравнения строки.
- Тесты: `TestIsAuthError_JWTValidation` (13 случаев, включая реальные сообщения
  из логов и НЕ-auth ошибки), `TestStatusForError`.


## v1.4.2 (28.09.2026) — feat(baseR): серверный поиск опций (К2/Т8)

> ЗАЧЕМ. `GET <entity>/options/<label>/<value>` отдаёт справочник ЦЕЛИКОМ: у крупных
> (сотрудники РДКБ — 2250) это секунды и выпадашка на 2000 строк, в которой не найти
> нужное. Клиенты выкручивались самодельными обработчиками (rdkb map — `/workers/search`).

- `GET <entity>/options/<label>/<value>?query=<подстрока>&limit=<n>` — поиск на
  СЕРВЕРЕ. Без `query` поведение прежнее (полный справочник).
- Белый список полей — у МОДЕЛИ: `SearchColumns() []string` (интерфейс `Searchable`).
  `query` НИКОГДА не подставляется в SQL как имя колонки — это исключает инъекцию
  через параметр поиска.
- Лимит обязателен: `SearchLimitDefault` (50) и `SearchLimitMax` (500);
  слишком большой `limit` зажимается, а не выполняется.
- `LOWER(col) LIKE LOWER(?)` вместо `ILIKE`: работает и в Postgres (прод), и в
  sqlite (тесты baseR) — `ILIKE` в sqlite — синтаксическая ошибка.
- У модели без `SearchColumns` запрос с `query` → **400** (не 500): клиент должен
  узнать, что справочник не searchable, а не получить тихо полный список.
- Тесты: `TestRepository_OptionsSearch_ByWhitelist`, `_Limit`, `_NotSearchable`,
  `TestHandler_Options_NotSearchable400` (проверены поломкой белого списка).

## v1.4.1 (20.09.2026) — fix(access): массивы не дают ложный 403

> Найдено на rdkb/map: сохранение помещения/контура у роли-инженера падало с 403
> (`нет права записи на поля: formedFromCodes`). Причина — `fetchOldRow` отдаёт
> `text[]` строкой-литералом PG (`"{}"`), а клиент шлёт JSON (`"[]"`); `stringify`
> давал `"{}" != "[]"` → `fieldChanged=true` → deny, хотя поле не менялось.

- `fieldChanged` сравнивает нормализованные значения: PG-литерал массива → JSON
  (`"{a,b}"` → `["a","b"]`, `"{}"` → `[]`), пустые контейнеры (`nil`/`""`/`[]`/
  `{}`/`null`) — один класс «пусто». Время — как и раньше, по инстансу.
- Тесты: `TestFieldChangedArrays` (6 случаев), `TestNormalizeValue`;
  `TestFieldChanged` (регрессия) зелёный.

## v1.4.0 (14.09.2026) — codegen: общий генератор TS-классов из Go-моделей

> Т8.1 (rdkb/TECH_DEBT.md): генератор был сервисной копией (rdkb/map и rdkb/incident
> держали идентичные `cmd/server/project` + `cmd/generate-ts`). Вынесен в sprob,
> чтобы копий не было во всех проектах экосистемы.

- `codegen` — пакет разбора Go-моделей в схемы (AST → Schema/Field): таблицы,
  json/bun-теги, связи (belongs-to/has-many/m2m), порядок объявления полей.
- `cmd/generate-ts` — CLI: `-service <name>` (заголовок файлов), `-models <path>`,
  `-out <dir>`. Запуск: из каталога сервера сервиса
  `go run github.com/pro-assistance-dev/sprob/cmd/generate-ts -service map -models .`.
- Исправления при выносе (были в сервисных копиях):
  * `NewProject(nil)` паниковал (разыменование конфига без проверки) — теперь nil безопасен;
  * `ModelsPath` игнорировался (всегда обход `.`) — теперь учитывается;
  * убраны отладочные `fmt.Println` (засоряли вывод генератора).
- Тесты: `codegen/project_test.go` (парсинг временного модуля, связи схем,
  порядок полей, идемпотентность, регрессия на nil-конфиг).

## v1.3.0 (04.09.2026) — helpers/analytics (общие агрегаты дашбордов)

> А5.3 (rdkb/TASKS.md): вынесено из rdkb map/hr `handlers/analytics` (код был идентичен),
> чтобы дашборды/агрегаты были переиспользуемы во всех проектах больницы.

- `helpers/analytics.Cache` — TTL-кэш агрегатов: `Get/Set/GetOrLoad/Reset`
  (проект держит экземпляр, журналы запрашивает мимо кэша).
- `helpers/analytics.LabelValue` + `SeriesRows(section, items)` / `SeriesValues(items)` —
  серии для ответов дашбордов и плоских выгрузок.
- map/hr переведены на пакет (локальные копии удалены).


## v1.2.0 (04.09.2026) — модуль access (матрица RACI + аудит + JWKS)

> С4.1 (rdkb/TASKS.md): движок access вынесен из `rdkb/map/server/access` в общий модуль
> `modules/access`, чтобы матрица доступа/журналы были во всех проектах больницы.
> Реестр сущностей — ПРОЕКТНЫЙ (`access.Register`), данные FM-системы остались в map.

### Новое: модуль `modules/access`

- `models`: `Role`, `AccessMatrix`, `AuditLog`, `AuthLog` (таблицы `roles`, `access_matrix`,
  `user_roles`, `audit_log`, `auth_log`); миграция модуля — схема `IF NOT EXISTS`
  (`modules/access/migrations`, подключается через `accessM.Init()` в списке миграций).
- Реестр: `Entity`/`FieldInfo` + `Register(list)`/`GetEntity`/`Entities` — движок общий,
  состав охраняемых сущностей задаёт проект.
- `NewMiddleware(h)` / `NewHandler(h, matrix)` — прежний API map: `AccessControl()`
  (enforcement + маскирование ответа), `Audit()` (журнал корректуры), `Matrix()`,
  `RolesFromRequest`/`UserCtx`/`VerifyTokenNoExp` (JWKS keycloak, HS256 fallback).
- Конфиг env: `ACCESS_ENFORCE`, `JWT_VERIFY`, `JWT_VERIFY_FAIL_OPEN`, `JWT_JWKS_URL`,
  `TOKEN_SECRET` (как в map); новые: `ACCESS_ADMIN_ROLE` (default `R00_ADMIN`),
  `ACCESS_APP_CLIENT` (default `map-app`).
- Аддитивно: map продолжает работать без изменений поведения (реестр регистрируется
  при старте); поведенческие тесты middleware перенесены и зелёные.


## v1.1.0 (03.09.2026) — тестируемость: конструкторы, testkit, Init→*Handler

> Из анализа `archive/analysis-sprob-di-2026-09-03.md` / `analysis-sprob-testability-2026-09-03.md`
> (DI-фреймворк не нужен; точечные правки, Т7 TECH_DEBT). Аддитивно; старые вызовы
> (`Init*`, `Init(h)` как statement, `basehandler.SetHelper`) работают как раньше.

### Новые публичные API

- `basehandler.NewR[T](h)` / `NewS[T](h, r)` / `NewH[T](h)` — конструкторы с явным helper;
  legacy `InitR/InitS/InitH/Init` — обёртки над ними (глобал `Helper` — default).
- `routing.WithHelper(h)` — авто-CRUD `InitR[T](api, …)` монтируется без глобала
  `basehandler.Helper` (тесты, изоляция).
- `handlers/*` и `modules/*/handlers/*`: `Init(h)` **возвращает `*Handler`** — цепочка
  handler→service→repository на полях экземпляра, методы не обращаются к пакетным глобалам.
  Глобалы `H/S/R` заполняются для совместимости (удаление — следующий major).
- `testkit` — тестовый харнесс: `NewSQLiteHelper(t, models…)` (sqlite in-memory + bun +
  авто-CREATE TABLE), `Token(h, userID, domainIDs…)` (JWT, секрет `TestSecret`).

### Изоляция состояния

- `middleware`: FTSP-кэш — экземпляр `FTSPStore` в `Middleware` (вместо пакетного глобала);
  удалён мёртвый `middleware/queries.go` (`Query`/`queriesMap`, ссылок не было).
- `metabase`: кэш карточек — поле `Handler.cards`.

### Чистка

- Удалён мёртвый `modules/buildings` (никем не использовался; вызов в роутинге был
  закомментирован) и мусорный `scrap/` (PDF/out.json) — Т5.1/Т5.3.
- Миграции: устранена коллизия версии `20240814123236` (forms/settings; settings →
  `20240814123303`); проверка в `bump.sh` теперь сравнивает числовые версии
  (легальна только пара `up`+`down`) — Т6.2.

### Тесты

- `routing`: авто-CRUD роут на sqlite без `SetHelper` (`WithHelper`);
- `middleware`: изоляция FTSP-кэша между экземплярами;
- `testkit`: создание таблиц, изоляция БД, валидация токена.
