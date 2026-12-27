---
name: product-android-homepage
description: Use when an Android app needs a homepage or landing page with a direct APK download, when such a page must go live on Cloudflare or update on every push, or when a new app version must reach an existing homepage. Also for "INSTALL_FAILED_UPDATE_INCOMPATIBLE" or "App not installed" after moving an app to a release key.
---

# Android app homepage

A plain HTML page in the app's own repo, under `site/`, with the signed APK beside it. The GitHub repo is private; Cloudflare publishes only `site/` on every push to `main`. The APK is built and signed on the Mac, so the key never leaves it.

Working examples: `~/personal/ada-tokek` and `~/personal/pulau-kancil` (`site/`, `wrangler.jsonc`). Copy the structure and give each app its own look. The Gradle project may sit in a subfolder such as `android/`; `site/` and `wrangler.jsonc` stay in the repo root.

## Who does what

| User | Claude |
|---|---|
| Creates the empty private GitHub repo | Builds the page, APK and config |
| Logs in to Cloudflare, presses Deploy | Commits and pushes, after a yes |
| Backs up the release key | Checks the live page |

Pushing to `main` publishes. Once the Worker is connected, say so whenever you ask for a push. A push does not build the APK: tell the user that game or app changes reach people only through "New version" below.

## First setup

1. **Release key.** Publish only an APK signed with the app's own release key, never `~/.android/debug.keystore`: people who installed a debug-signed copy cannot update to a release-signed one without losing their data. Keep `release.jks` and `key.properties` (`storeFile`, `keyAlias`, `password`) in `~/.android/<app>/`, outside git. Read them in the app's `build.gradle.kts` only if they exist, as `ada-tokek` does, and remove any line that signs the release with the debug key. Never print the password. The certificate name is readable in the APK, so use the app's name, not a person's:
   ```bash
   mkdir -p ~/.android/<app> && cd ~/.android/<app> && umask 077
   PW=$(openssl rand -hex 24)
   printf 'storeFile=%s\nkeyAlias=<app>\npassword=%s\n' "$PWD/release.jks" "$PW" > key.properties
   PW="$PW" keytool -genkeypair -keystore release.jks -alias <app> -keyalg RSA -keysize 4096 -validity 10000 -dname "CN=<App Name>" -storepass:env PW -keypass:env PW
   ```
   If the files already exist, use them; never make a second key. Ask the user to back up both files; without them nobody can be updated.
2. **App version** visible in the app, for example `BuildConfig.VERSION_NAME` on the settings page or the menu (needs `buildFeatures { buildConfig = true }`). A WebView app can pass it to the page in the address.
3. **Page**, in the app's language. Use a frontend design skill for the look. It contains:
   - the app itself first: something to try, or real pictures
   - download button to `download/<app>-<version>.apk`, with version, size and lowest Android version
   - install steps, plus help for Play Protect and Samsung Auto Blocker warnings
   - a "coming to Google Play" label that becomes a link when `PLAY_URL` in `site.js` is filled
   - `privacy.html`, matching the app's real permissions and stored data
   - credits that the sound, picture and font licences require
   - local fonts, pictures and scripts only, no trackers
4. **`wrangler.jsonc`** in the repo root, with `.wrangler/` in `.gitignore`:
   ```json
   {
     "name": "<app>",
     "compatibility_date": "<today>",
     "assets": { "directory": "./site" }
   }
   ```
   Test it: `npx wrangler deploy --dry-run`.
5. **APK in git**, only the newest one, in `site/download/`. Cloudflare takes files up to 25 MiB. If the APK is bigger, shrink it first (PNG to WebP usually helps most).
6. **Before the first push**, search the whole git history for keys, passwords and private photos or recordings, and confirm the repo is private: `curl -s -o /dev/null -w "%{http_code}" https://github.com/<owner>/<app>` gives 404 while `git ls-remote` works.
7. **Tell the user what becomes public**: the page, the APK, and any name or email on it. Then ask for the push.
8. **Cloudflare, by the user**, after the push: Workers & Pages, create, import the GitHub repo.

   | Field | Value |
   |---|---|
   | Project name | same as `name` in `wrangler.jsonc` |
   | Build command | empty |
   | Deploy command | `npx wrangler deploy` |
   | Production branch | `main` |
   | Preview builds, Cloudflare Access | off |

9. **Share picture.** When the user sends the live address, set `og:image` to the full `https://` address of the picture and push. This push also proves that automatic updates work.
10. Write the setup in the project's `CLAUDE.md`, and correct notes that say it has no remote.

## New version

1. Raise `versionCode` and `versionName`, build the release, keep a copy in `dist/`.
2. Replace the APK in `site/download/`. Change its name, version and size in `index.html`.
3. Check that `apksigner verify --print-certs` shows the release key, and open the APK on an emulator.
4. Commit and push after a yes, then do the live checks.
5. If the user wants it on a phone that has the app, see below.

## Live checks

- Every file in `site/` is identical on the live address, the APK included. Follow redirects: Cloudflare sends `/privacy.html` to `/privacy`.
- `CLAUDE.md`, `wrangler.jsonc`, `.git/config` and a source file give 404.
- The page works at 1440 and 390 px wide: no errors, no sideways scroll, no requests to other sites.
- After a later push, the live page changes by itself, usually within a minute or two.

## A phone that already has the app

Compare keys before installing: `apksigner verify --print-certs` on the new APK and on the installed one (`adb shell pm path <id>`, then `adb pull`).

- **Same key:** `adb -s <serial> install -r`.
- **Installed copy has the debug key, and the app saves data:** sign a separate copy with the debug key and install that. The data stays. Keep this copy out of `site/` and `dist/`. Tell the user this phone cannot take the homepage or Play Store APK.
  ```bash
  apksigner sign --ks ~/.android/debug.keystore --ks-pass pass:android --ks-key-alias androiddebugkey --out <scratch>/<app>-phone.apk dist/<app>-<version>.apk
  adb -s <serial> install -r <scratch>/<app>-phone.apk
  ```
- **Installed copy has the debug key, and the app saves nothing:** ask to uninstall once and install the release APK, so the phone can update from the homepage later.
- **Any other key:** stop and ask. Uninstalling erases the app's data, so it needs the user's clear yes.

Always name the device with `-s`. If the phone is missing, look on the other adb server ports too.

## Tell the user

Google requires developer verification for Android apps, with enforcement from 30 September 2026 in Indonesia, Brazil, Singapore and Thailand. Read Google's current pages before promising that a downloaded APK installs without extra steps.
