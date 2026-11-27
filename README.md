# :mouse: go-clicker

![CI Status](https://github.com/rusito-23/go-clicker/actions/workflows/continous_integration.yml/badge.svg)

Incremental game built in Go.

## :memo: Requirements


<details>
    <summary>Click to expand the dev requirements</summary>

- [golangci-lint](https://golangci-lint.run/usage/install/#local-installation)
- [pre-commit](https://pre-commit.com/#installation)
- [docker](https://docs.docker.com/get-docker/)
- go 1.16 or newer

</details>

## :wrench: Set up & Run

- Run `pre-commit install`
- Run `docker compose up --build`
- The app should start listening on `localhost:8080`

- The [docker file](./Dockerfile) uses [CompileDaemon](github.com/githubnemo/CompileDaemon) to automatically reload the app
- Run `docker compose exec database psql go-clicker-db -U root` to access the `postgresql` CLI and see the DB contents
- Run `go test ./...`, or `docker compose run --rm --no-deps --entrypoint go server test ./...` with Docker only, to run the tests

## :page_with_curl: API Docs

The app provides the following methods:

| Method | Path | Status | Response Example |
| --- | --- | --- | --- |
| `GET` | `/v1/game/ping` | `200` | <pre>{<br/>&nbsp;"message" : "pong"<br/>}</pre> |
| `POST` | `/v1/game` | `201` | <pre>{<br/>&nbsp;"game": {<br/>&nbsp;&nbsp;"external_id":"3f7ee89f-5bac-4622-8b60-bca93131e21b",<br/>&nbsp;&nbsp;"created_at":"2021-08-08T20:36:03Z",<br/>&nbsp;&nbsp;"updated_at":"2021-08-08T20:36:03Z",<br/>&nbsp;&nbsp;"click_score":0,<br/>&nbsp;&nbsp;"status":"created"<br/>&nbsp;}<br/>}</pre> |
| `GET` | `/v1/game/:external_id` | `200` | <pre>{<br/>&nbsp;"game": {<br/>&nbsp;&nbsp;"external_id":"3f7ee89f-5bac-4622-8b60-bca93131e21b",<br/>&nbsp;&nbsp;"created_at":"2021-08-08T20:36:03Z",<br/>&nbsp;&nbsp;"updated_at":"2021-08-30T23:08:23Z",<br/>&nbsp;&nbsp;"click_score":11,<br/>&nbsp;&nbsp;"status":"started"<br/>&nbsp;}<br/>}</pre> |
| `PUT` | `/v1/game/:external_id/click` | `200` | <pre>{<br/>&nbsp;"game": {<br/>&nbsp;&nbsp;"external_id":"3f7ee89f-5bac-4622-8b60-bca93131e21b",<br/>&nbsp;&nbsp;"created_at":"2021-08-08T20:36:03Z",<br/>&nbsp;&nbsp;"updated_at":"2021-08-30T23:08:23Z",<br/>&nbsp;&nbsp;"click_score":11,<br/>&nbsp;&nbsp;"status":"started"<br/>&nbsp;}<br/>}</pre> |
| `DELETE` | `/v1/game/:external_id` | `200` | <pre>{<br/>&nbsp;"game": {<br/>&nbsp;&nbsp;"external_id":"3f7ee89f-5bac-4622-8b60-bca93131e21b",<br/>&nbsp;&nbsp;"created_at":"2021-08-08T20:36:03Z",<br/>&nbsp;&nbsp;"updated_at":"2021-08-30T23:10:05Z",<br/>&nbsp;&nbsp;"click_score":11,<br/>&nbsp;&nbsp;"status":"finished"<br/>&nbsp;}<br/>}</pre> |
| `GET` | `/v1/game/scoreboard?count=2` | `200` | <pre>{<br/>&nbsp;"games":[<br/>&nbsp;&nbsp;{<br/>&nbsp;&nbsp;&nbsp;"updated_at":"2021-08-30T23:10:05Z",<br/>&nbsp;&nbsp;&nbsp;"click_score":11<br/>&nbsp;&nbsp;},{<br/>&nbsp;&nbsp;&nbsp;"updated_at":"2021-08-07T00:38:49Z",<br/>&nbsp;&nbsp;&nbsp;"click_score":3<br/>&nbsp;&nbsp;}<br/>&nbsp;]<br/>}</pre> |

- `POST /v1/game/`, with a trailing slash, also creates a game.
- A game goes from `created` to `started` with its first click. Each click adds 1 to its `click_score`.
- `DELETE` finishes a game in any state. Finishing a game that is already finished changes nothing.
- The scoreboard lists only `finished` games, highest `click_score` first. Between equal scores, the game finished first comes first. For a finished game, `updated_at` is the time it finished.
- `count` is optional, defaults to `10`, and must be a whole number from `1` to `100`.

Errors respond with a message:

| Status | Message | When |
| --- | --- | --- |
| `400` | <pre>{<br/>&nbsp;"message": "Invalid count parameter"<br/>}</pre> | The scoreboard `count` is not a whole number from `1` to `100` |
| `404` | <pre>{<br/>&nbsp;"message": "Game not found"<br/>}</pre> | No game has the given `external_id` |
| `412` | <pre>{<br/>&nbsp;"message": "Invalid game state"<br/>}</pre> | Clicking a `finished` game |
| `500` | <pre>{<br/>&nbsp;"message": "Failed to create game"<br/>}</pre> | The database failed. The message is `Failed to create game`, `Failed to update game` or `Failed to retrieve games`, depending on the method |
