<p align="center">
  <img src="docs/assets/logo.jpg" alt="BackZilla" style="max-width: 400px; width: 100%;" />
</p>

**Backzilla** est une application Go fun et robuste pour sauvegarder automatiquement vos bases de données (MySQL/PostgreSQL) et fichiers locaux, avec transfert SFTP, planification cron et nettoyage automatique. Il vous permet à travers un seul fichier, sauvegarder plusieurs bases de données MYSQL, PostgreSQL et/ou des fichiers et enfin transférez-les sur plusieurs serveurs ou en local.

---

## 🚀 Fonctionnalités

- 🔄 Sauvegarde plusieurs bases de données MySQL & PostgreSQL 
- 📁 Archivage de fichiers locaux
- ⏰ Planification via cron
- 🧹 Nettoyage automatique des anciens fichiers
- 🌐 Transfert sécurisé via SFTP

---

## 🗂️ Structure du Projet

```bash
backzilla/
├── cmd/
│   └── main.go                 # Point d'entrée principal
├── config/
│   └── config.yaml             # Fichier de configuration YAML
├── logs/
│   └── backup.log              # Fichier de log
├── services/
│   ├── database.go             # Gestion des sauvegardes des bases de données
│   ├── files.go                # Gestion des fichiers locaux et archivage
│   ├── sftp.go                 # Gestion des transferts SFTP
│   ├── scheduler.go            # Gestionnaire de planification et multitâches
│   ├── cleanup.go              # Suppression des fichiers anciens
├── shared/
│   └── config.go               # Structures partagées
├── go.mod                      # Dépendances Go
├── go.sum                      # Sommes de contrôle des dépendances
├── README.md                   # Documentation du projet

```
---

## ⚙️ Prérequis

- **Go** : Version 1.19 ou supérieure.
- **Commandes externes** :
   - `mysqldump` pour les bases de données MySQL.
   - `pg_dump` pour les bases de données PostgreSQL.
- **Dépendances Go** : Installez les dépendances via `go mod tidy`.

---

## 🛠️ Installation

```bash
git clone https://gitlab.com/open-ivoire/backzilla.git
cd backzilla
go mod tidy
go build -o backzilla cmd/main.go
```

---

## 🧾 Configuration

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

## ▶️ Exécution

### En arrière-plan (Linux systemd)

Pour exécuter le binaire comme un service en arrière-plan, créez un fichier d'unité système pour `systemd`. Voici un exemple :
Fichier d'unité système (`/etc/systemd/system/backzilla.service`)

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

- `ExecStart` : Spécifie le chemin du binaire et le chemin du fichier de configuration YAML.
- `Restart` : Redémarre le service automatiquement en cas de crash.
- `User` : L'utilisateur sous lequel le service s'exécute (veillez à utiliser un utilisateur avec des permissions appropriées).
- `WorkingDirectory` : Répertoire où se trouve votre binaire.

#### Activation et Lancement du Service :

```bash
sudo systemctl daemon-reload
sudo systemctl enable backzilla
sudo systemctl start backzilla
```

### En mode manuel

Lancez le service avec le fichier de configuration spécifié :
```bash
./backzilla -C config/config.yaml
```
#### Exécution Immédiate

Pour exécuter immédiatement sans planification, utilisez le drapeau --run-now :
```bash
./backzilla --run-now -C config/config.yaml
```

---

## 🧹 Nettoyage Automatique

La suppression des fichiers anciens est contrôlée par le champ `enable_cleanup`. Par défaut, elle est activée (`true`). Pour désactiver cette option, modifiez la configuration YAML :

```yaml
backup:  enable_cleanup: false
```

---

## 📜 Logs

Les logs sont enregistrés dans `logs/backup.log`.

Les logs peuvent être suivis avec la commande suivante (Si vous avez crée un service):
```bash
journalctl -u backzilla -f
```

---

## 📦 Dépendances Go

- `github.com/robfig/cron/v3`
- `github.com/pkg/sftp`
- `golang.org/x/crypto/ssh`
- `gopkg.in/yaml.v2`

---

## 🌐 Site Web

➡️ [Voir la démo GitLab Pages](https://codiaby.gitlab.io/backzilla)

Modifiez `config/config.yaml` pour définir :
- Bases de données
- Répertoire des sauvegardes
- Paramètres du serveur SFTP
- Planning au format cron
