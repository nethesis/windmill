# Ronzinante

### Configuration:

- `/opt/windmill/ronzinante/conf.json`

```json
{
    "db_user": "root",
    "db_password": "YourMariaDBPassWordHere"
}
```

### Check status
- `systemctl status ronzinante`

### API enpoints
- `/api/sessions`
    - `GET /` get all connected sessions info (`server ID`, `vpn IP`, `timestamp`)
    - `GET /<session-id>` get specific session info
    - `POST /` create new session (used by `/opt/windmill/helpers/windmill-auth`)
    - `PUT /<session-id>` update session info data (used by `/opt/windmill/helpers/windmill-accounting`)
    - `DELETE /<session-id>` delete a session

- `/api/histories`
    - `GET /` get all histories (sessions information data)
    - `GET /<server-id>` get histories of specific server
    - `PUT /<server-id>` update session history (used by `/opt/windmill/helpers/windmill-disconnect`)

- `/api/logs`
    - `GET /` get all operator connections
    - `GET /<session-id>` get an operator connection of specific session
    - `POST /` record the start of an operator connection (used by `/opt/windmill/helpers/windmill-start-ssh`)
    - `PUT /<log-id>` record the end of an operator connection (used by `/opt/windmill/helpers/windmill-start-ssh`)

- `/api/report`
    - `GET /` operator connections to units, without Session IDs. Tunnels opened without any connection
      have empty `id`, `operator`, `start` and `end`. Optional filters:
        - `operator`
        - `unit`: Server ID, repeated or comma-separated
        - `session`: Session ID
        - `from`, `to`: `YYYY-MM-DD`, inclusive
        - `format`: `json` (default) or `csv`

      Example: `curl 'http://localhost:8080/api/report?operator=mario&from=2026-12-01&format=csv'`

When a tunnel is closed, its operator connections still open are closed too.
