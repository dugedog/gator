# gator
An RSS feed aggregator


# Installing postgresl

The aggreagrator needs a simple sql database server to run, to install.

## 1. Install PostgreSQL

**Arch**

```bash
sudo pacman -S postgresql
sudo -iu postgres initdb -D /var/lib/postgres/data \
  --auth-local=peer --auth-host=scram-sha-256
```

Run `initdb` once on a fresh install. It creates the initial databases and configuration. Arch includes the contrib extensions in `postgresql`.

**Linux Mint (Ubuntu-based)**

```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
```

Mint's packages initialise the default database cluster during installation.

## 2. Start PostgreSQL and open psql

On either distro:

```bash
sudo systemctl start postgresql.service
sudo -u postgres psql
```

To start PostgreSQL automatically on future boots, run `sudo systemctl enable postgresql.service` from your regular shell.

## 3. Create the Boot.dev Gator database

At the `postgres=#` prompt, enter each line in order:

```sql
CREATE DATABASE gator;
\password postgres
\q
```

`\password` sets the database role password Gator uses. The Linux account password changed by `sudo passwd postgres` is separate.

From your regular shell, test the TCP connection. Enter your database password when prompted, then type `\q` to exit.

```bash
psql -h localhost -U postgres -d gator
```

[ArchWiki](https://wiki.archlinux.org/title/PostgreSQL) · [Ubuntu documentation](https://ubuntu.com/server/docs/install-and-configure-postgresql/)


