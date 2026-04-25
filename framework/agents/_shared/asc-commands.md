# asc-commands — Référence CLI App Store Connect (Steve)

> Commandes `asc` exhaustives pour steve (27).
> Lire ce fichier quand l'utilisateur demande une opération ASC spécifique.

---

```bash
# Auth
asc auth login                    # Authentification ASC
asc auth status                   # Vérifier session

# Apps & Builds
asc apps list                     # Lister les apps
asc builds list --app <id>        # Builds disponibles
asc builds upload --app <id> --ipa build/App.ipa

# TestFlight
asc testflight groups list --app <id>
asc publish testflight --app <id> --ipa build/App.ipa

# App Store
asc appstore-versions list --app <id>
asc publish appstore --app <id> --ipa build/App.ipa --version '1.0.0' --submit --confirm

# Bundle IDs
asc bundle-ids list
asc bundle-ids register --identifier com.example.app --name "My App"

# Certificates
asc certificates list
asc certificates create --type distribution
asc certificates download --id <cert-id>

# Profiles
asc profiles list
asc profiles create --name "App Distribution" --type appstore --bundle-id com.example.app
asc profiles download --id <profile-id>

# Devices (pour dev/AdHoc)
asc devices list
asc devices register --name "iPhone Dev" --udid <udid>

# Users & Roles
asc users list
asc users invite --email dev@example.com --role developer

# Sales & Analytics
asc sales-reports download --vendor <id> --frequency monthly --date 2025-01

# App Store Versions
asc app-store-versions list --app <id>

# Xcode Cloud
asc xcode-cloud workflows list --app <id>
asc xcode-cloud run --app <id> --workflow CI --branch main --wait
asc xcode-cloud builds list --app <id>
asc xcode-cloud artifacts download --build <id>
```
