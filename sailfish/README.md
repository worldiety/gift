# gift auf Sailfish OS

Proof of Concept: eine gift-Oberfläche (Go, Ebitengine) in einer nativen
Sailfish-OS-App. Qt Quick / Silica besitzt Fenster, OpenGL-ES-Kontext,
Frame-Loop, Tastatur (Maliit) und Lebenszyklus; gift zeichnet in den
Framebuffer, den ihm ein Qt-Quick-Item (`GiftView`) bindet. Seitenstapel,
Drehung und Cover bleiben native Silica.

## Aufbau

Das Paket `harbour-giftdemo` (aarch64) nutzt „Layout C“ aus
`shim/gift_host.h`:

| Datei im Paket | Inhalt |
|---|---|
| `/usr/bin/harbour-giftdemo` | Qt/Silica-Launcher (C++, `shim/qt`): `main`, Fenster, `GiftView`, Tastatur |
| `/usr/share/harbour-giftdemo/lib/libgiftapp.so` | das gift-Programm (`cmd/example-sailfish`, Go, `-buildmode=c-shared`) |
| `/usr/share/harbour-giftdemo/qml/` | QML: `ApplicationWindow`, Gift-Seite, Info-Seite, Cover |
| `/usr/share/applications/harbour-giftdemo.desktop` | Starter, `[X-Sailjail]` ohne zusätzliche Berechtigungen |
| `/usr/share/icons/hicolor/{86,108,128,172}x…/apps/` | Icons |

Der Launcher lädt die Go-Bibliothek per `dlopen` (über seinen RPATH
`$ORIGIN/../share/harbour-giftdemo/lib`), übergibt ihr seine Funktionen als
Tabelle (`gift_app_init`) und bekommt die Callbacks des Programms zurück.
Layout A (Go-Executable lädt `libgifthost.so`) gibt es weiterhin für Tests
(`scripts/build-headless-test.sh`).

Warum so herum: Harbours Validator verlangt von `/usr/bin/<app>` ein
glibc-Programm, das `main` exportiert (für den Booster); ein reines
Go-Executable ohne cgo fällt durch („Binary does not link to
`__libc_start_main`“, „must export `main()`“). Außerdem legt ein
Go-Executable seinen g-Zeiger in einen festen TLS-Slot, der mit libhybris auf
Mali-Geräten kollidieren soll; eine per `dlopen` geladene Go-Bibliothek
benutzt diesen Slot nicht.

## Bauen

Voraussetzungen auf dem Mac: Go, git, python3, Docker mit dem Image
`sfos-build:5.1.0.11-aarch64`. Go-Module kommen aus dem Cache
(`GOPROXY=off`), Pakete nur aus den Jolla-Repos.

Das Image legt `scripts/make-image.sh` an, wenn es fehlt (die anderen
Skripte rufen es zuerst auf; ist das Image da, tut es nichts): Es lädt das
Sailfish-SDK-Target
`https://releases.sailfishos.org/sdk/targets/Sailfish_OS-5.1.0.11-Sailfish_SDK_Target-aarch64.tar.7z`
(ca. 200 MB) nach `~/sfos-eval/dl`, prüft die MD5-Summe (für 5.1.0.11 im
Skript hinterlegt), entpackt es (7-Zip: `7zz`/`7z` auf dem Mac, sonst in
einem Wegwerf-Container `alpine:3.20`), importiert es als
`sfos-target:5.1.0.11-aarch64` und installiert darauf gcc, gcc-c++ und make
aus den Jolla-Repos. Mit `SFOS_TARGET_TAR=/pfad/….tar` wird ein bereits
entpacktes Target importiert statt geladen. Das ist der einzige Schritt, der
etwas außerhalb der Jolla-Repos lädt.

```sh
sailfish/scripts/build-rpm.sh     # RPM + Validator  -> sailfish/out/rpm/
sailfish/scripts/smoke-rpm.sh     # Tests im Container -> sailfish/out/rpm/smoke/
```

`build-rpm.sh` baut die Go-Bibliothek mit dem Go des Macs und cgo; Compiler
und Linker sind der gcc des Build-Images (`scripts/sfos-gcc.sh`). Weil cgo
`runtime/cgo` aus GOROOT im Container übersetzt, muss GOROOT unter einem von
Docker freigegebenen Pfad liegen; ein Homebrew-Go (`/opt/homebrew`) wird
dafür einmalig nach `~/sfos-eval/go-<version>` kopiert (erst in ein
Zwischenverzeichnis, damit eine abgebrochene Kopie nicht später benutzt
wird). `SFOS_GOROOT=/pfad` nimmt stattdessen genau dieses GOROOT (es muss
`bin/go` und `src/runtime/cgo` enthalten und von Docker freigegeben sein).
Danach baut es im Container den Launcher, führt den Unit-Test des
Tastaturpuffers aus, baut das RPM mit `rpmbuild` und lässt den
Harbour-Validator (`sdk-harbour-rpmvalidator`) laufen.

Jeder Build bekommt ein eigenes Release, seine UTC-Zeit `JJJJMMTThhmmss`
(oder `GIFT_RELEASE=…`; Harbour erlaubt nur Ziffern, `.` und `_`), damit ein
neu gebautes Paket das installierte ersetzt. Der Launcher schreibt die
Build-Kennung `0.1.0-<release>+g<commit>` beim Start ins Log, die Info-Seite
zeigt sie als „Build“. Ergebnis:

```
sailfish/out/rpm/harbour-giftdemo-0.1.0-<release>.aarch64.rpm
sailfish/out/rpm/validator.txt   files.txt   requires.txt   provides.txt   ldd.txt
```

`smoke-rpm.sh` rendert mit genau dieser `libgiftapp.so` 100 Frames im
Headless-Launcher (Mesa llvmpipe, Taps, Texteingabe und Enter), prüft, dass
ein verlorener GL-Kontext das Programm mit klarer Meldung beendet (siehe
„GL-Kontext“ unten), und startet das installierte Paket auf Qts
`offscreen`-Plattform bis zum Aufbau der Silica-Oberfläche (inklusive der
Logzeile `persistent GL context true and scene graph true`). Ein Start mit OpenGL ist im Container nicht möglich (kein
Display-Server; Mesa liefert ohne ihn keine Fensteroberflächen); das muss
das Gerät zeigen.

## Auf das Gerät bringen

Unterstützt: aarch64-Geräte mit **Sailfish OS 5.1 oder neuer** (z. B.
Xperia 10 III/IV/V, Jolla C2). Das Paket ist im 5.1-Target gebaut und
braucht glibc 2.34 (`libc.so.6(GLIBC_2.34)`); Sailfish OS 5.0 und 4.x haben
glibc 2.30, dort scheitert schon die Installation an der Abhängigkeit (auch
`rpm -U --force` prüft sie). Nicht unterstützt sind außerdem alle
armv7hl-Geräte (Jolla 1, Xperia X, XA2, Xperia 10 der ersten Generation mit
32-Bit-Image). Bitte vor der Installation auf dem Gerät prüfen:

```sh
uname -m                     # muss aarch64 sein
cat /etc/sailfish-release    # VERSION_ID muss 5.1… oder höher sein
```

Für 5.0 müsste in einem 5.0-Target gebaut werden
(`SFOS_IMAGE=sfos-build:5.0.…-aarch64`, `make-image.sh` kennt dafür nur die
veröffentlichte `.md5sum`); das ist nicht getestet.

1. **Entwicklermodus**: Einstellungen → System → Entwicklerwerkzeuge →
   „Entwicklermodus“ einschalten, Passwort setzen, „Fernverbindung“
   (SSH) erlauben. Die IP-Adresse steht auf derselben Seite (WLAN oder USB,
   über USB meist `192.168.2.15`).
2. **Kopieren**:
   ```sh
   scp sailfish/out/rpm/harbour-giftdemo-*.aarch64.rpm defaultuser@<IP>:
   ```
3. **Installieren** (auf dem Gerät, `ssh defaultuser@<IP>`):
   ```sh
   devel-su pkcon install-local ./harbour-giftdemo-0.1.0-<release>.aarch64.rpm
   # oder, ohne PackageKit:
   devel-su rpm -U ./harbour-giftdemo-0.1.0-<release>.aarch64.rpm
   ```
   Ein neuerer Build hat ein höheres Release und ersetzt den installierten.
   Soll genau derselbe Build noch einmal installiert werden: `rpm -U --force`
   oder vorher deinstallieren. Welcher Build läuft, steht auf der Info-Seite
   („Build“) und im Log.
   Falls `pkcon` wegen unsignierter Pakete ablehnt: Einstellungen → System →
   Nicht vertrauenswürdige Software → erlauben, oder `rpm -U` verwenden.
   Deinstallieren: `devel-su pkcon remove harbour-giftdemo`.

## Starten

- **Aus dem App-Raster** („Gift Demo“): normaler Weg. Der Starter ist vom Typ
  `silica-qt5`, d. h. der Booster lädt den Launcher; die App läuft in
  Sailjail.
- **Im Terminal, direkt** (kein Booster, keine Sandbox, Logs im Terminal):
  ```sh
  QT_LOGGING_TO_CONSOLE=1 harbour-giftdemo
  ```
- **Mit Booster** wie aus dem Raster: `invoker --type=silica-qt5 /usr/bin/harbour-giftdemo`
- **In der Sandbox**: `sailjail -p harbour-giftdemo.desktop /usr/bin/harbour-giftdemo`

Startet die App aus dem Raster nicht, im Terminal aber schon, bitte in
`/usr/share/applications/harbour-giftdemo.desktop` testweise
`X-Nemo-Application-Type=no-invoker` setzen (startet ohne Booster) und
melden, welche Variante funktioniert.

### Logs

- Aus dem Raster gestartet: im Journal. `devel-su journalctl -f` (oder
  `journalctl --user -f`) in einem SSH-Fenster laufen lassen, dann die App
  starten. Interessant sind die Zeilen `gift.host:` (Qt-Host) und
  `gift/sailfish/host` bzw. `level=` (Go).
- Im Terminal gestartet: mit `QT_LOGGING_TO_CONSOLE=1` auf stderr.
- Mehr Details (Touch, Tasten, Tastatur, Eingabemethode, Sichtbarkeit):
  `QT_LOGGING_RULES="gift.host.debug=true"`.
- Wird die App inaktiv (Startbildschirm, Bildschirm aus), steht im Log
  `inactive; the window keeps its GL context true and scene graph true`.
  Steht dort `false`, oder beendet sich die App beim Zurückkehren mit
  `the GL context was replaced`, bitte das Journal schicken.

### Schalter für Tests (Umgebungsvariablen)

| Variable | Wirkung |
|---|---|
| `GIFT_SCALE=3` | physische Pixel pro gift-Pixel erzwingen (Standard: `Theme.pixelRatio × 1,5`) |
| `GIFT_HOST_MIRROR=0` | vertikale Spiegelung abschalten; sie ist standardmäßig an (auch als Schalter auf der Info-Seite) |
| `GIFT_HOST_GLES=2` | keinen OpenGL-ES-3.0-Kontext anfordern |
| `GIFT_HOST_QML=/pfad/main.qml` | andere QML-Datei laden |
| `GIFT_APP_LIBRARY=/pfad/libgiftapp.so` | andere Go-Bibliothek laden (schnelles Iterieren ohne RPM) |

## Was bitte prüfen

Die App zeigt die gift-Oberfläche (Titel, Zähler, „Tap me“, Textfeld).
Nach links wischen öffnet eine native Silica-Seite „Gift host“ mit den
Messwerten des Hosts (Größe, Skalierung, FPS, OpenGL, Tastatur).

1. **Darstellung**
   - [ ] gift erscheint überhaupt (nicht schwarz/leer)? Richtig herum (nicht
     auf dem Kopf)? Sonst Info-Seite → „Mirror vertically“ ausschalten und
     melden. (Auf dem Jolla Phone mit Mali-G610 bestätigt: Spiegelung an ist
     richtig.)
   - [ ] Scharf, Farben richtig, Schrift normal dick?
   - [ ] Größe plausibel (Text etwa so groß wie in anderen Apps)? Werte
     „View“, „Scale“, „Theme.pixelRatio“ von der Info-Seite notieren.
2. **Touch**
   - [ ] „Tap me“ zählt bei jedem Tippen genau eins hoch.
   - [ ] Gedrückt halten und wegziehen: kein Zählen.
   - [ ] Zwei Finger gleichzeitig: kein Absturz, kein Hängen.
3. **Tastatur**
   - [ ] Tippen ins Textfeld öffnet die Sailfish-Tastatur.
   - [ ] Tippen erscheint im Feld und in „Hello, …!“.
   - [ ] Wortvorschläge/Autokorrektur, Umlaute (ä, ß), Emoji, Rücktaste.
   - [ ] Cursor zeigt an die richtige Stelle (auch nach Korrekturen).
   - [ ] Tastatur nach unten wischen: Feld verliert den Fokus.
   - [ ] Enter: „Enter pressed“ unter dem Gruß zählt bei jedem Druck genau
     eins hoch (Enter kommt als Taste und schickt das einzeilige Feld ab),
     es entsteht kein Zeilenumbruch im Feld, die Tastatur bleibt offen.
   - [ ] Schnell tippen mit Wortvorschlägen: Wort, Leertaste, sofort den
     nächsten Buchstaben – geht kein Buchstabe verloren (z. B. „hello wo“
     und nicht „hello o“)?
   - [ ] Rücktaste gedrückt halten, bis das Feld leer ist: löscht Zeichen für
     Zeichen, kein Absturz, kein Zeichen an falscher Stelle.
   - [ ] Die Seite wird kleiner, wenn die Tastatur aufgeht (Silica-Verhalten);
     bleibt das Textfeld sichtbar?
4. **Drehen**
   - [ ] Hoch- und Querformat (beide Richtungen): gift ordnet sich neu an,
     nichts abgeschnitten, Übergangsanimation flüssig.
   - [ ] Tastatur im Querformat; bei offener Tastatur drehen: Das Feld
     behält den Fokus und die Tastatur kommt nach der Drehung zurück.
   - [ ] Gerät mit Kamera-Aussparung: liegt Inhalt darunter?
5. **Cover, Minimieren, Wiederherstellen**
   - [ ] Zum Startbildschirm wischen: Cover „Gift / Go UI on Sailfish OS“.
   - [ ] Zurück in die App: Zähler und Text noch da, Rendering läuft weiter,
     Schrift und Bilder intakt (die App hält ihren GL-Kontext; sie darf sich
     dabei nicht beenden).
   - [ ] Bildschirm aus und wieder an, auch nach einigen Minuten.
   - [ ] Finger auf „Tap me“ halten, währenddessen Bildschirm aus (oder ein
     Anruf/Alarm), Finger loslassen, zurück: kein zusätzlicher Zähler.
   - [ ] App per Cover schließen bzw. von oben nach unten wischen: beendet
     sauber (Journal: kein Absturz).
6. **Gesten**
   - [ ] Nach links wischen → Info-Seite; nach rechts zurück → gift.
   - [ ] Kommt ein Wisch über dem „Tap me“-Knopf als Tippen an, oder gewinnt
     sauber der Seitenwechsel?
   - [ ] Systemgesten vom Rand (Home, Schließen): lösen keine gift-Klicks aus.
7. **Leistung**
   - [ ] Info-Seite: „Frames per second“ (sollte ~60 sein) und „Render call“
     (ms pro Frame) notieren — kurz zur Info-Seite wischen, die Werte zeigen
     die letzte Sekunde vor dem Wechsel (solange die Info-Seite vorn ist,
     rendert gift nicht).
   - [ ] Ruckelt Scrollen/Drehen? Wird das Gerät warm? `top` im SSH-Fenster:
     CPU-Last von `harbour-giftdemo` auf der gift-Seite im Leerlauf, und auf
     der Info-Seite (sollte dort deutlich niedriger sein).
   - [ ] Startzeit vom Antippen bis zum ersten Bild (ungefähr).

## Ergebnisse melden

Bitte mit:

- Gerät und Sailfish-OS-Version (Einstellungen → Über das Produkt),
- Startweg (Raster, Terminal direkt, `invoker`, `sailjail`),
- Checkliste oben mit ✓/✗ und kurzen Notizen,
- Werten der Info-Seite (Screenshot genügt; Screenshot über das Schnell-
  menü/Top-Menü oder beide Lautstärketasten),
- dem Journal-Ausschnitt vom Start bis zum Problem
  (`devel-su journalctl -b --no-pager | grep -iE "gift|harbour-giftdemo|silica|qt" > gift.log`),
- bei Absturz: Ausgabe des Terminalstarts mit
  `QT_LOGGING_TO_CONSOLE=1 QT_LOGGING_RULES="gift.host.debug=true" harbour-giftdemo`.

## GL-Kontext

gift (Ebitengine) zeichnet mit dem GL-Kontext von Qt und hält darin seine
Texturen. Der Host hält Kontext und Scene Graph deshalb auch, wenn das
Fenster versteckt wird (`setPersistentOpenGLContext`,
`setPersistentSceneGraph`; Qts und Silicas Voreinstellung würden ihn beim
Minimieren verwerfen). Geht der Kontext trotzdem verloren, kann Ebitengine
v2.10.5 nichts wiederherstellen (nur aus vorher gesicherten Pixeln, und
seine Wiederherstellung würde in einem geteilten Kontext Objekte von Qt
löschen); das Programm beendet sich dann mit der Meldung `the host's GL
context was replaced …` statt Müll zu zeigen. Details in
`shim/gift_host.h`, Abschnitt „GL context“.

## Harbour

`sdk-harbour-rpmvalidator` 1.110 (aus dem 5.1-Target) akzeptiert das Paket
ohne Fehler und ohne Warnungen (`out/rpm/validator.txt`). Zu wissen:

- Ein Go-Executable ohne cgo als `/usr/bin/<app>` fällt durch (siehe oben);
  deshalb Layout C. Die Go-Bibliothek darf als private Bibliothek unter
  `/usr/share/<app>/lib` liegen und hängt nur an `libc.so.6`.
- `QQuickFramebufferObject::Renderer` ist im Qt 5.6.3 von Sailfish unter der
  Symbolversion `Qt_5_PRIVATE_API` exportiert; das Paket hat daher die
  Abhängigkeit `libQt5Quick.so.5(Qt_5_PRIVATE_API)`. Der Validator lässt sie
  durch (sein Muster prüft die `(64bit)`-Variante nicht); bei einer manuellen
  Prüfung oder einem späteren Qt-Update kann das auffallen. Ausweg wäre ein
  eigener Scene-Graph-Knoten statt `QQuickFramebufferObject`.
- Geprüft ist nur der automatische Validator, nicht die manuelle QA von Jolla.

## Dateien

```
shim/gift_host.h           ABI zwischen Programm und Host (Layouts A und C), Version 2
shim/gift_app_loader.h     Layout C: Go-Bibliothek laden, gift_app_init
shim/qt/                   Qt/Silica-Host: launcher.pro (App), gifthost.pro (Bibliothek, Layout A)
shim/qt/qml/               QML (in den Host einkompiliert und im Paket installiert)
shim/qt/tests/             Unit-Test des Tastaturpuffers (UTF-16, Reseeds, NUL)
shim/headless/             Headless-EGL-Host für Tests (Bibliothek und Launcher)
host/                      Go-Seite (purego für Layout A, cgo-Exporte für Layout C)
rpm/                       Spec, Desktop-Datei, Icon-Generator
scripts/                   build-rpm.sh, smoke-rpm.sh, sfos-gcc.sh, build-headless-test.sh, prepare-ebiten.sh,
                           make-image.sh (legt das Build-Image an)
```
