# Deployment

Es gibt zwei Wege: **Docker Compose** (am einfachsten) oder eine **manuelle Installation** mit systemd und Caddy.

## Docker Compose

Das Image enthält Frontend und Backend. Caddy läuft als zweiter Container davor und kümmert sich um HTTPS.

```bash
cp .env.example .env        # DOMAIN und DATA_DIR anpassen
mkdir -p data && sudo chown -R 10001:10001 data
docker compose up -d --build
```

- **`DATA_DIR`** in `.env` legt fest, wo die Datenbank auf dem Host liegt (Standard `./data`). Dort landen `learNuggget.db` und der Ordner `backups/`. Der Ordner muss dem User `10001` gehören, unter dem die App im Container läuft.
- **`DOMAIN=localhost`** zum lokalen Ausprobieren unter `https://localhost` (Caddy erzeugt dafür ein lokales Zertifikat, der Browser warnt einmal).
- Ohne Caddy, nur über HTTP (z. B. hinter einem eigenen Proxy): `APP_ENV=development` setzen, sonst wird das Session-Cookie über HTTP nicht gesendet und die Anmeldung schlägt fehl.
- Update: `git pull && docker compose up -d --build`. Die Datenbank bleibt in `DATA_DIR` erhalten.

Nur das Image bauen und ohne Compose starten:

```bash
docker build -t learnuggget .
docker run -d -p 127.0.0.1:3000:3000 -v /pfad/zur/datenbank:/data learnuggget
```

## Manuelle Installation

Anleitung für einen Linux-Server (Debian/Ubuntu) mit [Caddy](https://caddyserver.com/) als Reverse Proxy.
Caddy liefert das Frontend aus, leitet `/api` an das Go-Backend weiter und kümmert sich um HTTPS.

```text
Browser ──HTTPS──> Caddy ──┬── /api/*  ──> Go-Backend (127.0.0.1:3000)
                           └── alles andere ──> /opt/learnuggget/dist
```

### 1. Bauen (lokal)

```bash
npm run build
cd backend && GOOS=linux GOARCH=amd64 go build -o backend .
```

`GOARCH=arm64` nehmen, wenn der Server ARM hat.

### 2. Server vorbereiten

```bash
sudo useradd --system --home /opt/learnuggget --shell /usr/sbin/nologin learnuggget
sudo mkdir -p /opt/learnuggget/data /opt/learnuggget/backups
sudo chown -R learnuggget:learnuggget /opt/learnuggget/data /opt/learnuggget/backups
sudo chmod 700 /opt/learnuggget/data /opt/learnuggget/backups
```

`backend/backend` nach `/opt/learnuggget/backend` und den Inhalt von `dist/` nach `/opt/learnuggget/dist` kopieren.

### 3. Backend als Dienst

`learnuggget.service` nach `/etc/systemd/system/` kopieren, `ALLOWED_ORIGINS` auf die echte Domain setzen, dann:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now learnuggget
```

### 4. Caddy

Caddy installieren, `Caddyfile` nach `/etc/caddy/Caddyfile` kopieren, `DOMAIN=deine-domain.de` in `/etc/default/caddy` eintragen und `sudo systemctl reload caddy` ausführen.
Der DNS-Eintrag der Domain muss auf den Server zeigen und die Ports 80 und 443 müssen offen sein. Port 3000 bleibt zu.

## Umgebungsvariablen des Backends

| Variable | Bedeutung | Standard |
| --- | --- | --- |
| `APP_ENV` | `production` schaltet Secure-Cookie, Gin-Release-Mode und kein Access-Log ein | leer (Entwicklung) |
| `LISTEN_ADDR` | Adresse der API | `:3000`, in Produktion `127.0.0.1:3000` |
| `ALLOWED_ORIGINS` | CORS-Origins, mit Komma getrennt. Leer = CORS aus (reicht, wenn Frontend und API dieselbe Adresse haben) | lokale Dev-Adressen; in Produktion leer |
| `TRUSTED_PROXIES` | IPs, deren `X-Forwarded-For` geglaubt wird | `127.0.0.1,::1` |
| `BACKUP_DIR` | Ordner für tägliche Datenbank-Backups | leer = keine Backups |
| `BACKUP_RETENTION_DAYS` | Wie viele Tage Backups bleiben | `7` |
| `DB_PATH` | Pfad der SQLite-Datei | `learNuggget.db` im Arbeitsordner |
| `STATIC_DIR` | Ordner mit dem gebauten Frontend. Gesetzt: das Backend liefert es aus und erwartet die API unter `/api` | leer |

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
