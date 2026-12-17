# Passkeys

Passkeys sind optional. In der Container-Konfiguration muss die exakte HTTPS-Adresse gesetzt sein, unter der Benutzer Hammond öffnen, beispielsweise:

```dotenv
HAMMOND_PASSKEY_ORIGIN=https://hammond.home.lab
SESSION_COOKIE_SECURE=1
```

Der Reverse Proxy muss den ursprünglichen Host an Hammond weiterreichen. HTTPS muss im Browser ohne Zertifikatsfehler funktionieren. Bei einer privaten CA muss deren Root-Zertifikat auf dem Gerät vertrauenswürdig installiert sein. Alternativ kann eine eigene öffentliche Domain mit einem öffentlich vertrauenswürdigen Zertifikat und internem DNS verwendet werden.

Mit bestehendem Benutzerkonto anmelden, unter Einstellungen einen Passkey hinzufügen und die Geräteabfrage bestätigen. Anschließend auf der Anmeldeseite „Mit Passkey anmelden“ wählen. Benutzername/Passwort und SSO bleiben verfügbar. Mehrere Passkeys können registriert werden. Vor dem Entfernen eines Passkeys einen anderen Anmeldeweg sicherstellen.

Die Zugangsdaten sind an den Hostnamen gebunden. Bei einem Wechsel des Hostnamens müssen Passkeys erneut registriert werden. Portable Backups enthalten keine Passkey-Zugangsdaten. Nach einer Wiederherstellung müssen sie erneut registriert werden. Den normalen Datenbank- und Wiederherstellungsschutz beachten.

Bei Docker Compose die Variable auch in einer selbst verwalteten Compose-Datei an den Container weitergeben. Vor dem Upgrade ein Backup erstellen und zunächst mit einem separaten Test-Volume prüfen.
