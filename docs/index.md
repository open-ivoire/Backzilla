![BackZilla](assets/logo.jpg)

**Backzilla** est une application Go robuste pour sauvegarder automatiquement vos bases de données (MySQL/PostgreSQL) et fichiers locaux, avec transfert SFTP, planification cron et nettoyage automatique. Sauvegardez plusieurs bases de données MYSQL, PostgreSQL et/ou des fichiers et enfin transférez-les sur plusieurs serveurs et en local à travers un seul fichier de configuration en YAML.

---

## Fonctionnalités

- Sauvegarde MySQL & PostgreSQL
- Archivage de fichiers locaux
- Planification via cron
- Nettoyage automatique des anciens fichiers
- Transfert sécurisé via SFTP

---

## Structure du Projet

```
backzilla/
├── cmd/
│   └── main.go
├── config/
│   └── config.yaml
├── logs/
│   └── backup.log
├── services/
│   ├── database.go
│   ├── files.go
│   ├── sftp.go
│   ├── scheduler.go
│   ├── cleanup.go
├── shared/
│   └── config.go
├── go.mod
├── go.sum
├── README.md
```

---

## Prérequis

- **Go** : Version 1.19 ou supérieure
- **Commandes externes** :
  - `mysqldump` pour MySQL
  - `pg_dump` pour PostgreSQL
- **Dépendances Go** : `go mod tidy`

---

## Installation

```bash
git clone https://gitlab.com/open-ivoire/backzilla.git
cd backzilla
go mod tidy
go build -o backzilla cmd/main.go
```

---

## Configuration

Modifiez `config/config.yaml` :

```yaml
databases:
  - name: "example_db"
    type: "mysql"
    user: "root"
    password: "motdepasse_mysql"
    address: "localhost"
    remote_directory: "/remote/mysql_backups/"
files:
  - path: "/path/to/local/file.txt"
    remote_directory: "/remote/files/"
backup:
  directory: "/local/backups/"
  retention_days: 7
  max_concurrency: 3
  enable_cleanup: true
server:
  address: "sftp.example.com:22"
  user: "example_user"
  password: "motdepasse"
schedule: "0 3 * * *"
```

---

## Exécution

### En arrière-plan (Linux systemd)

Créez un fichier d'unité système `/etc/systemd/system/backzilla.service` :

```ini
[Unit]
Description=Service de sauvegarde planifiée
After=network.target

[Service]
ExecStart=/chemin/vers/votre/binaire/backzilla -C /chemin/vers/config.yaml
Restart=always
User=votre_utilisateur
WorkingDirectory=/chemin/vers/votre/repertoire
```

Activez et lancez le service :

```bash
sudo systemctl daemon-reload
sudo systemctl enable backzilla
sudo systemctl start backzilla
```

### En mode manuel

```bash
./backzilla -C config/config.yaml
```

Exécution immédiate :

```bash
./backzilla --run-now -C config/config.yaml
```

---

## Nettoyage Automatique

La suppression des fichiers anciens est contrôlée par `enable_cleanup` dans la configuration YAML :

```yaml
backup:
  enable_cleanup: false
```

---

## Logs

Les logs sont enregistrés dans `logs/backup.log`.

Pour suivre les logs avec systemd :

```bash
journalctl -u backzilla -f
```

---

## Dépendances Go

- `github.com/robfig/cron/v3`
- `github.com/pkg/sftp`
- `golang.org/x/crypto/ssh`
- `gopkg.in/yaml.v2`

---

## Liens

- [Code Source](https://gitlab.com/open-ivoire/backzilla)

---