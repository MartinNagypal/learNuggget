# Deployment

Anleitung für einen Linux-Server (Debian/Ubuntu) mit [Caddy](https://caddyserver.com/) als Reverse Proxy.
Caddy liefert das Frontend aus, leitet `/api` an das Go-Backend weiter und kümmert sich um HTTPS.

```text
Browser ──HTTPS──> Caddy ──┬── /api/*  ──> Go-Backend (127.0.0.1:3000)
                           └── alles andere ──> /opt/learnuggget/dist
```

## 1. Bauen (lokal)

```bash
npm run build
cd backend && GOOS=linux GOARCH=amd64 go build -o backend .
```

`GOARCH=arm64` nehmen, wenn der Server ARM hat.

## 2. Server vorbereiten

```bash
sudo useradd --system --home /opt/learnuggget --shell /usr/sbin/nologin learnuggget
sudo mkdir -p /opt/learnuggget/data /opt/learnuggget/backups
sudo chown -R learnuggget:learnuggget /opt/learnuggget/data /opt/learnuggget/backups
sudo chmod 700 /opt/learnuggget/data /opt/learnuggget/backups
```

`backend/backend` nach `/opt/learnuggget/backend` und den Inhalt von `dist/` nach `/opt/learnuggget/dist` kopieren.

## 3. Backend als Dienst

`learnuggget.service` nach `/etc/systemd/system/` kopieren, `ALLOWED_ORIGINS` auf die echte Domain setzen, dann:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now learnuggget
```

## 4. Caddy

Caddy installieren, `Caddyfile` nach `/etc/caddy/Caddyfile` kopieren, `DOMAIN=deine-domain.de` in `/etc/default/caddy` eintragen und `sudo systemctl reload caddy` ausführen.
Der DNS-Eintrag der Domain muss auf den Server zeigen und die Ports 80 und 443 müssen offen sein. Port 3000 bleibt zu.

## Umgebungsvariablen des Backends

| Variable | Bedeutung | Standard |
| --- | --- | --- |
| `APP_ENV` | `production` schaltet Secure-Cookie, Gin-Release-Mode und kein Access-Log ein | leer (Entwicklung) |
| `LISTEN_ADDR` | Adresse der API | `:3000`, in Produktion `127.0.0.1:3000` |
| `ALLOWED_ORIGINS` | CORS-Origins, mit Komma getrennt | lokale Dev-Adressen; in Produktion leer |
| `TRUSTED_PROXIES` | IPs, deren `X-Forwarded-For` geglaubt wird | `127.0.0.1,::1` |
| `BACKUP_DIR` | Ordner für tägliche Datenbank-Backups | leer = keine Backups |
| `BACKUP_RETENTION_DAYS` | Wie viele Tage Backups bleiben | `7` |

## Logs und Datenschutz

- **Gin** schreibt in Produktion kein Access-Log. Im Log landen nur Fehler aus `LogError`, ohne IP-Adressen.
- **Caddy** schreibt ohne `log`-Block keine Access-Logs.
- **journald** begrenzen, z. B. in `/etc/systemd/journald.conf`: `MaxRetentionSec=14day`, dann `sudo systemctl restart systemd-journald`.
  Diese Zahl ist dein `{{LOG_RETENTION_DAYS}}` in der Datenschutzerklärung.

## Backups

Das Backend legt jede Nacht um 00:00 (und einmal beim Start) `learNuggget-JJJJ-MM-TT.db` in `BACKUP_DIR` an und löscht Backups, die älter als `BACKUP_RETENTION_DAYS` sind.
Diese Zahl gehört als `{{BACKUP_RETENTION_DAYS}}` in die Datenschutzerklärung.
Die Backups liegen auf demselben Server. Kopiere sie regelmäßig woandershin, sonst sind sie beim Ausfall der Platte mit weg.

**Wiederherstellen:** Dienst stoppen, `learNuggget.db`, `-wal` und `-shm` in `data/` löschen, das Backup als `data/learNuggget.db` kopieren, Dienst starten.
