# Gift: Architektur- und Implementierungsplan

Status: Entwurf zum Review, Revision 2, 2026-09-13. Noch keine implementierte API.

Dieses Dokument beschreibt den ersten vertikalen Prototyp und seine Grenzen.
Codebeispiele sind API-Skizzen, keine bereits kompilierten Zusagen. Erst nach
Review beginnt die Implementierung.

Modulpfad: `github.com/worldiety/gift`. Toolchain: Go 1.27 (generische
Methoden), Ebitengine 2.10.1. Die go.mod ist bereits entsprechend gesetzt;
Ebitengine wird in Schritt 1 gepinnt.

## 1. Festgelegte Ziele

- SwiftUI-artige, deklarative Go-API nach Variante A: konkrete Value-Views und
  fluent Modifier, heterogene Kinderlisten ueber eine schmale View-Schnittstelle.
- Generics und generische Methoden dort, wo sie Typsicherheit oder konkrete
  Speicherung verbessern. Keine Reflection im regulaeren Layout-/Renderpfad.
- Rendererunabhaengige Deklaration, gemeinsames Layout und ein CGO-freies
  Ebitengine-Desktop-Backend.
- Zielplattform: Raspberry Pi 4 und Pi 5, Raspberry Pi OS 64-Bit,
  X11/XWayland, hardwarebeschleunigtes Mesa, 1920x1080 bei 60 Hz.
  Desktop-Ziele daneben: macOS und Linux; Windows 11 als Best-Effort-Ziel
  seit Abschnitt 43, geprueft auf einem Windows-PC des Nutzers, nicht in
  der Abnahmematrix. Android und iOS als experimentelle Ziele seit
  Abschnitt 52, geprueft im Emulator und im Simulator (iPhone und iPad),
  ebenfalls nicht in der Abnahmematrix.
- Erster Aufschlag enthaelt VStack, HStack, Text, Button und eine virtuelle
  Bildergalerie mit 10.000 bis 100.000 Eintraegen.
- Border, abgerundete Formen und Shadow gehoeren zum ersten Aufschlag.
  Ein experimentelles glassartiges Material zeigt die Effektarchitektur.
- Image-Loading, Metadaten-Probing, Thumbnail-Erzeugung und Caching werden vom
  Framework gesteuert. Standardquellen: lokales Dateisystem und HTTP.
- Eingabe umfasst Maus, Tastatur und einfache Touch-Gesten (Tap, Drag-Scroll,
  kinetisches Scrollen). Siehe Abschnitt 6.
- Beispiele liegen unter cmd/example-*; Tests auf der Zielhardware uebernimmt
  der Nutzer. Lokal werden Korrektheit, Builds und Allokationsziele geprueft.

60 fps ist ein zu validierendes Ziel, keine bereits nachgewiesene Eigenschaft.
Insbesondere Glass-Effekte und kaltes Nachladen erhalten eigene Messszenarien.
Die Abnahmeschwellen stehen in Abschnitt 13.

## 2. Was wir von Nago uebernehmen

Uebernehmen: normale Go-Funktionen zur Komposition, kleine Value-Views,
typisierten State und Widgets als Kombination weniger Primitiven.

Nicht uebernehmen: die Gleichsetzung von Renderknoten und Transportprotokoll,
vollstaendige Root-Rebuilds fuer jede visuelle Aenderung, window-weite State-IDs,
Callstack-basierte Identitaet und reflektive Gleichheitspruefung als Standard.

Nagos Browser erledigt Layout, Text, Scrolling und viele Effekte selbst. Gift
muss diese Aufgaben ausdruecklich modellieren; der Desktop-Renderer ist nicht
bloss ein alternativer Ausgabekanal fuer denselben Protokollbaum.

Es wird kein Nago-Code kopiert. Dessen eigene Lizenz ist nicht mit einer
allgemeinen Erlaubnis zur Uebernahme gleichzusetzen.

## 3. Package-Struktur

```text
gift/                       Modulwurzel, Package gift
  geom/                     Geometrie und numerische Einheiten
  ui/                       Views, Modifier und zusammengesetzte Controls
  asset/                    Bildquellen, Collections, Lade- und Cache-Service
  render/                   Backend-Vertrag, Display-Listen, Ressourcen
  backend/
    ebiten/                 Fenster, Eingabe, Text und GPU-Ausgabe
  metrics/                  Messung und Bericht, hinter Build-Tag giftmetrics
  gifttest/                 Testharness fuer Anwendungen, siehe Abschnitt 13
  font/
    inter/                  Eingebettete Schrift, optional, siehe Abschnitt 17
    ibmplexmono/            Eingebettete Schrift, optional, siehe Abschnitt 17
  icon/
    outline/                Eingebettete Icons, optional, siehe Abschnitt 21
    solid/                  Eingebettete Icons, optional, siehe Abschnitt 21
  clipboard/                Zwischenablage per purego, optional, Abschnitt 19
  notify/                   Benachrichtigungen des Systems, Abschnitt 43
  tray/                     Icon in Menueleiste und Infobereich, Abschnitt 47
  filedialog/               Dateidialog des Systems, Abschnitt 48
  internal/
    dbus/                   D-Bus ohne cgo, Client und Server, Abschnitte 43, 47, 48
    scene/                  Indexierte retained Nodes und Handles
    layout/                 Layoutalgorithmen, Masonry-/Zeilenindex
    text/                   Shaping, Messung, Zeilenumbruch, Glyphenschluessel
    stress/                 Parametrisierte Lastszene als Fixture
    example/                Gemeinsame Hilfen der Beispiele
    icon/                   Icon-Format, Rasterer und Stroker
    iconsvg/                SVG-Teilmenge, nur fuer den Generator
  cmd/
    example-counter/
    example-gallery/
    example-effects/
    gift-stress/
    gift-icongen/
```

Stand nach Review-Gate 8. `metrics`, `gifttest` und `internal/stress` sind
nach dem urspruenglichen Entwurf dazugekommen und standen bisher nicht im
Baum. `cmd/example-layout` ist entfallen; siehe Abschnitt 12 Schritt 2.

`font/*`, `icon/*` und `clipboard` sind mit den Abschnitten 17, 21 und 19
dazugekommen. Sie enthalten Bytes und eine Registrierung, sonst nichts:
keine Views, kein Layout, keine Ein-/Ausgabe. Sie importieren `ui`, weil der
Typ, den sie liefern oder registrieren, dort liegt; sie stehen damit
**oberhalb** von `ui`, in derselben Stellung wie `cmd/`. Kein Paket innerhalb
von gift nennt sie, sie sind ausschliesslich ueber einen Side-Effect-Import
oder eine ausdrueckliche Nennung durch die Anwendung erreichbar. Die Richtung
der Abhaengigkeiten aus diesem Abschnitt bleibt dadurch unveraendert.

`notify`, `tray` und `filedialog` sind mit den Abschnitten 43, 47 und 48
dazugekommen. Sie sprechen mit dem Betriebssystem, nicht mit dem Frame, und
erreichen den UI-Executor nur ueber eine uebergebene `Post`-Funktion
(`filedialog.Present` ueber den Token seiner Komponente). `tray` importiert
`ui` allein fuer `ui.Symbol`, `filedialog` `ui` und `ui/filepicker` fuer
seine View und den Typ `Mode`; beide stehen damit wie `clipboard` oberhalb
von `ui`, und kein Paket innerhalb von gift nennt eines der drei. Ihr
gemeinsamer Unterbau fuer Linux ist `internal/dbus`.

`internal/iconsvg` ist bewusst intern und wird nur vom Generator benutzt: es
ist eine Teilmenge von SVG fuer genau einen Korpus und keine Zusage, SVG zu
koennen.

Die Modulwurzel wird als `github.com/worldiety/gift` importiert. Kein
weiteres Verzeichnis gift innerhalb des Moduls und kein generischer
pkg/-Sammelordner.

| Package | Verantwortlichkeit | Darf nicht enthalten |
| --- | --- | --- |
| gift | App, View-Vertrag, Build-Context, Scope, State, Binding, Lifecycle, Scheduling | Ebitengine-Typen, Datei-/HTTP-Loader |
| geom | Point, Size, Rect, Insets, Constraints, Transformationen | Views, State, Backend |
| ui | Layout-Views, Text, Image, Button, Gallery, Styles und Material-Deklaration | GPU-Objekte, Netzwerkarbeit |
| asset | Source, Metadata, Collection, asynchrone Pipeline, persistenter Thumbnail-Cache | Views, UI-State, Ebitengine |
| render | Backend-Vertrag, Zeichenoperationen, Textmessung, Ressourcen-Handles, Faehigkeiten | Widgets, Transportprotokoll, App-State |
| backend/ebiten | Ebitengine-Adapter, Glyphenausgabe, Texture-, Target- und Effektverwaltung | Galerie-Layout, fachliche Controls, Shaping-Logik |
| internal/scene | Speicherlayout und Wiederverwendung der Nodes | Abhaengigkeit zur Modulwurzel gift |
| internal/layout | Gemeinsames Layout und raeumliche Indizes | Ebitengine und asset-I/O |
| internal/text | Rendererunabhaengiges Shaping und Zeilenumbruch | GPU-Objekte, Atlasverwaltung |

Vorgesehene Abhaengigkeitsrichtung:

```text
cmd/example-* ---> ui ---> gift ---> render ---> geom
       |           |  \      |
       |           |   \     +----> internal/scene
       |           |    +--------> internal/layout, internal/text
       |           +----> asset
       +----> backend/ebiten ---> gift, render, geom, internal/text
```

`ui` benutzt `internal/layout` und `internal/text` direkt; Layoutalgorithmen
und Zeilenumbruch gehoeren nicht in die Modulwurzel. Die internen Hilfspakete
duerfen render/geom verwenden, aber nicht gift zurueckimportieren. Lifecycle und
Orchestrierung bleiben deshalb zunaechst in gift. Der asset-Service liefert
CPU-Ergebnisse; die UI-Integration reicht diese ueber den rendererneutralen
Ressourcenvertrag weiter.

`internal/text` liefert Shaping-Ergebnisse als Glyph-ID-, Position- und
Font-Referenzlisten. Nur `backend/ebiten` kennt den Glyph-Atlas. Dadurch
benutzen Messung und Ausgabe zwingend dieselben Shaping-Ergebnisse.

Fuer Android und iOS (Abschnitt 52) kommen in `backend/ebiten` vier Dateien
hinzu, ohne die Richtung zu aendern: `mobile.go` (`NewGame`), `ime.go` (die
Systemtastatur ueber `exp/textinput`), `safearea.go` und `back.go`. Die
letzten beiden halten prozessweiten Zustand, wie es das Backend schon fuer
die Ablage unter macOS (`activeMacDrops`) tut: je einen Briefkasten fuer
`SetSafeArea` und fuer `Back`/`CanGoBack` (die letzte Meldung bzw. die
offenen Anfragen und Meldungen der Geste), und beide wecken dasselbe Spiel
(`platformGame`). Die Plattform meldet auf ihrem eigenen Thread, das Spiel
holt die Meldung auf der UI-Goroutine ab. Kern und `ui` kennen nur
rendererneutrale Begriffe (`App.SetSafeArea`, `TextInputClient`,
`App.SetPlatformKeyboardActive`, `App.Back`, `App.CanGoBack`,
`App.BackCancel`, `App.SetBackGestureEdge`, `BackHandler`); `backend`
importiert `ui` weiterhin nicht.

Skalierung erfolgt entlang dieser Grenzen, nicht durch ein Package je Widget
oder durch einen presentation/core-Sammelbereich. Loader und Caches koennen
spaeter als Unterpakete von asset ausgegliedert werden, sobald ihre APIs stabil
und eigenstaendig nuetzlich sind. Kein vorsorgliches Aufteilen in mehrere Module.

## 4. Oeffentliche API: Variante A

```go
func Counter(ctx *gift.Context) gift.View {
    count := ctx.State("count", 0)

    return ui.VStack(
        ui.Text("Counter").FontSize(24),
        ui.Text(strconv.Itoa(ctx.Read(count))),
        ui.HStack(
            ui.Button(ui.Text("-"), func() {
                count.Set(count.Get() - 1)
            }),
            ui.Button(ui.Text("+"), func() {
                count.Set(count.Get() + 1)
            }),
        ).Gap(8),
    ).Gap(16).Padding(24)
}
```

- Views sind kurzlebige Beschreibungen. Dauerhafte Identitaet liegt im Scope
  und im retained Baum, nicht in einer einzelnen View-Struct-Kopie.
- Heterogene Kinderlisten verwenden View-Interfaces nur an der Build-Grenze.
  Im Frame-Hotpath wird kein rekursiver Interface-View-Baum ausgewertet.
- Modifier geben konkrete Typen zurueck. Keine gemeinsamen Modifier-Interfaces,
  deren Methoden manche Widgets stillschweigend ignorieren.
- Generische Methoden stehen auf konkreten Typen wie Context. Der View- und
  Backend-Vertrag hat gewoehnliche, nicht generische Interface-Methoden.
- Go-Generics garantieren weder vollstaendige Monomorphisierung noch Inlining
  oder Allokationsfreiheit. Escape-Analyse und Benchmarks entscheiden.

### Styling endet an der View-Grenze

Nachtrag aus WU-C. Variante A hat eine Konsequenz, die der urspruengliche Plan
nicht ausgesprochen hat: **Modifier ueberleben die `gift.View`-Grenze nicht.**
Sie sind auf konkreten Typen deklariert; sobald ein Wert in `gift.View` geboxt
ist, sind sie weg.

Daraus folgt konkret:

- `gift.Component("row", Row).Padding(8)` kompiliert nicht und kann es nicht.
  Der sanktionierte Weg ist `ui.VStack(gift.Component(...)).Padding(8)`, also
  genau der zusaetzliche Knoten, den das Feld-Design bei Blaettern vermeidet.
- Eine Hilfsfunktion `func Card(title string) gift.View` ist vom Aufrufer nicht
  stylebar. Wiederverwendbare Widgets muessen entweder einen konkreten Typ
  zurueckgeben oder Style-Parameter entgegennehmen.
- Die API-Flaeche waechst multiplikativ: jede Modifier-Methode mal jedes Widget.
  Bei Text, Image, Button und Gallery kommen dutzende Einzeiler-Forwarder dazu,
  und der Compiler meldet nicht, wenn einer vergessen wurde.

  **Entschieden nach WU-G: nicht generieren, sondern pruefen.** Mit `Box`,
  `Stack`, `Overlay`, `Spacer` und `Text` liegen rund 70 solcher Einzeiler vor,
  die in §4 genannte Schwelle ist also erreicht. Ein Generator loest aber das
  falsche Problem: der Fehlerfall "Methode vergessen" ist ein Compilerfehler an
  der Aufrufstelle, kein stilles Fehlverhalten. Ein Generator kostet dafuer
  einen Buildschritt, einen `go:generate`-Vertrag und eine zweite Stelle, an
  der man `func (t TextView) Padding` suchen muss.

  Stattdessen: ein Test, der ueber alle exportierten View-Typen reflektiert und
  den gemeinsamen Modifier-Satz mit korrekter Signatur einfordert. Er faengt
  genau den realen Fehler, kostet rund dreissig Zeilen und haelt den Code
  greppbar. Faellig mit WU-H.

Das ist kein Argument fuer gemeinsame Modifier-Interfaces; die bleiben
abgelehnt. Es ist die ehrliche Formulierung des Preises: **Styling ist eine
Eigenschaft der konkreten Konstruktionsstelle, nicht etwas, das man auf eine
beliebige `View` anwenden kann.**

### Ownership der Kinderslices

`ui.VStack(a, b, c)` erzeugt ein frisches, vom Compiler alloziertes Slice; Gift
darf es behalten. `ui.VStack(items...)` uebergibt dagegen das Slice des Aufrufers
ohne Kopie.

Vertrag: **ab Uebergabe gehoert das Slice Gift.** Der Aufrufer darf es weder
veraendern noch weiterverwenden. Wer ein wiederverwendetes Puffer-Slice besitzt,
muss selbst kopieren oder den Builder mit expliziter Kopiersemantik nutzen.
Value-Semantik ist keine Deep-Copy-Zusage. Im Debug-Build wird die Slice-Identitaet
zwischen zwei Builds geprueft und eine Verletzung gemeldet.

### Komponenten

Eine normale Hilfsfunktion erzeugt keinen eigenen State-Scope. Wiederverwendbare
zustandsbehaftete Komponenten werden explizit als Komponenten gemountet:

```go
ui.VStack(
    gift.Component("left-counter", Counter),
    gift.Component("right-counter", Counter),
)
```

## 5. State, Binding und Lifecycle

- `ctx.State("name", initial)` liefert einmalig initialisierten, typisierten
  State innerhalb der aktuellen Komponenteninstanz. Gleiche lokale Keys in
  unterschiedlichen Komponenten sind erlaubt.
- Der Standardweg verwendet vergleichbare Werte und `==`. Fuer andere Werte
  gibt es einen ausdruecklichen Comparator-/Versionsweg, kein DeepEqual-Default.
- `ctx.Read(state)` liest und registriert die Abhaengigkeit zum aktuellen Scope.
  `state.Get()` liest ohne Abhaengigkeit, etwa in einem Eventhandler.
- `state.Set(value)` ist der eindeutige Aenderungsweg. Aenderungen werden bis zum
  naechsten Build zusammengefasst. Kein separates Notify zur normalen Verwendung.
- `state.Binding()` verbindet Lesen und Schreiben fuer Controls, ohne Ownership
  zu uebertragen. Binding-Konsumenten registrieren ihre Abhaengigkeit ebenfalls.
- State lebt bis zum Unmount seines Scopes, nicht bis zum Auslassen eines Lookups.
  Ein gecachter, nicht neu gebauter Teilbaum bleibt gemountet.
- Dynamische Kinder brauchen stabile Modell-Keys. Typwechsel unter gleichem
  State-Key wird mit einer klaren Diagnose abgewiesen.
- Abhaengigkeiten werden nach einem erfolgreichen Build aktualisiert; nicht
  mehr gelesene States invalidieren den Scope danach nicht weiter.
- UI-State gehoert einem UI-Executor. Worker-Ergebnisse werden gepostet und vor
  Annahme auf Scope-/Request-Generation geprueft. Keine Callbacks unter Locks.
- Scrolloffset, Hover, Pressed und Animation sind lokaler Praesentationszustand.
  Sie sollen keinen fachlichen Root-Rebuild erzwingen.
- Dauerhafte Galerieauswahl lebt beim Collection-Owner, nicht im recycelten Tile.

Praesentationszustand, der einen Neuaufbau ueberleben muss, liegt in der
Knoten-Nutzlast und nicht im View, im Layouter oder im Painter: diese drei
werden bei jedem Aufbau neu erzeugt. Fuer das Scrollen ist das
`ScrollIndicatorState`, fuer Steuerelemente `ControlState` — Griffpunkt einer
laufenden Geste, Ausgangswert und Startzeitpunkt einer laufenden Animation.
Geschrieben wird er aus dem Interactor und aus dem Layouter; der Layoutdurchlauf
ist die einzige Stelle, an der ein Knoten bemerken kann, dass ein *Aufbau*
seinen Wert veraendert hat. Der Painter liest ihn und schreibt ihn nie.

Zwei Regeln dazu, beide aus Review-Gate 12 und beide teuer erkauft. Erstens:
ein Nutzlastfeld, das nicht bei jedem Aufbau aus dem Element aufgefrischt wird,
wird beim **Unmount** in `nodeData.release()` geleert, neben `scroll`, `ia` und
`xform` — nicht beim Mount. Der Unterschied ist sichtbar, weil die Nutzlast
recycelt wird: ein Test, der einen Knoten in *einem* Update austauscht, trifft
den recycelten Platz nie, weil der Abgleich erst alle neuen Kinder mountet und
danach die uebrig gebliebenen abraeumt. Ein solcher Test ist gruen, auch wenn
das Leeren ganz fehlt. Zweitens: gift stellt einem deaktivierten Knoten keine
Ereignisse zu. Ein Steuerelement, das waehrend einer Geste deaktiviert wird,
bekommt sein Loslassen also nie und kann sich nicht selbst aufraeumen. Die
Geste wird dort beendet, wo die Deaktivierung angewandt wird. Ein Wachposten
im Widget selbst ist dort unerreichbar und darum kein zusaetzlicher Schutz,
sondern eine irrefuehrende Behauptung.

Ein Knoten kennt einen dritten Zustand neben gemountet und abgeraeumt:
**gemountet und aus dem Bild genommen** (`Element.Hidden`). Er wird nicht
gezeichnet, ist kein Zeigerziel und steht nicht in der Fokusreihenfolge; sein
Zustand, seine Scrolloffsets und sein halb getippter Text bleiben. Aufbau und
Layout laufen weiter, weil ein sauberer Teilbaum ohnehin nicht gemessen wird
und das Ueberspringen eines schmutzigen die Arbeit nur in den Frame
verschieben wuerde, in dem er wieder sichtbar wird — also genau dorthin, wo
sie als Ruckler auffaellt. Das ist die eine Kosten, die ein verborgener Tab
nicht spart, und sie gehoert benannt statt weggeredet.

Wer den Fokus oder einen erfassten Zeiger haelt, waehrend seine Ebene
verborgen wird, verliert ihn dort, wo verborgen wird. Ein Unmount findet nicht
statt, es raeumt also sonst niemand auf. Das ist keine Feinheit: ein erfasster
Zeiger wird ohne Treffertest zugestellt, ein Regler unter dem Finger schreibt
also weiter, waehrend ihn niemand sieht. Und jede Repaint-Anmeldung eines
verborgenen Teilbaums wird **beendet**, nicht auslaufen gelassen.

Daraus folgt eine Regel ueber diesen Abschnitt hinaus. Wird einem Knoten vom
Kern etwas weggenommen, das er selbst haelt — Fokus, Erfassung, Hover —, dann
muss er davon erfahren, auch wenn das mitten in einem Build geschieht und auch
wenn er deaktiviert ist. Sonst gibt er seine Anmeldungen nie frei. Eine
Zustellung, die waehrend der Rekonziliation nicht laufen darf, wird
**aufgeschoben** und im selben Update nachgeholt, nicht verworfen.

Eine Abhaengigkeit gehoert dem Scope, der sie gelesen hat. `ctx.Read`
registriert sie auf dem Component-Scope, in dem es aufgerufen wurde; `Get`
registriert nichts und ist das, was ein Eventhandler benutzt. Eine Wurzel, die
alle Zustands-Slots liest, ist eine Wurzel, die von allem invalidiert wird —
und ein Wurzel-Rebuild baut auch jeden verborgenen Tab neu auf, denn ein
verborgener Teilbaum wird nach der Regel oben absichtlich gebaut und
layoutet. Jeder Schirm bekommt deshalb eine eigene `gift.Component` und liest
dort nur die Slots, die er zeigt.

Beide Fehlerrichtungen sind lautlos, und das ist der Grund, warum das hier
steht: zu wenige `Read` und ein Schreibvorgang invalidiert nichts — der Wert
stimmt, der Handler laeuft, der Schirm bewegt sich nicht. Zu viele, und ein
Schreibvorgang baut Schirme neu auf, die von ihm nicht abhaengen; dann sieht
alles richtig aus und das Geraet ist langsam. Gemessen an
`cmd/example-kitchensink`, ein Tipp auf eine Zeile der Einstellungen: vorher
702 µs und 6255 Allokationen — ein voller Wurzel-Rebuild —, nachher 70 µs und
485. Auf einem Pi 4 sind das 42 Prozent gegen 4 Prozent des Frame-Budgets, pro
Tipp, und bei einem Regler pro Frame der Geste.

Noch kein allgemeiner Signal-/Effect-Graph, keine implizite Goroutine-Sicherheit
fuer State und keine magische Erkennung von In-place-Mutationen an Maps/Slices.

## 6. Frame-Modell

Dieser Abschnitt haelt fest, was Ebitengine tatsaechlich anbietet, weil das die
Invalidierungsarchitektur bestimmt.

### Ebitengine-Realitaet

- `Update` und `Draw` sind entkoppelt. Vor einem `Draw` koennen mehrere `Update`
  laufen, bei hoher Last auch keiner.
- `Draw` erhaelt den Screen. Standardmaessig wird er jeden Frame geloescht.
  Es gibt **kein** partielles Neuzeichnen des Bildschirms durch Dirty Rects.
- Ebitengine exponiert keine GL-Version, keine Extensions und keine
  GPU-Speicherabfrage. Eine capability-basierte Qualitaetswahl ist nicht moeglich.

### Konsequenz: was Invalidierung spart und was nicht

Gift zeichnet **jeden Frame die vollstaendige sichtbare Display-Liste neu.**
Es gibt keine Composite-Invalidierung im Sinne von "nur der geaenderte
Bildschirmausschnitt wird angefasst". Frueher formulierte Erwartungen dazu
werden hiermit zurueckgenommen.

Invalidierung spart deshalb gezielt CPU-Arbeit, nicht Fuellrate:

| Stufe | Was entfaellt bei Nichtaenderung |
| --- | --- |
| Build | Kein Aufruf der View-Funktionen, keine Interface-Allokationen |
| Layout | Kein Measure/Arrange, keine Neuberechnung des Galerieindex |
| Text | Kein Shaping, kein Zeilenumbruch, keine Glyph-Atlas-Aenderung |
| Paint | Keine Neuerzeugung der Display-Liste, nur Transform-Patch |
| Effekt-Cache | Kein Blur-Rerender fuer Shadow und Glass |

Reines Scrollen darf deshalb weder Text neu formen noch den View-Baum neu bauen.
Es fuehrt aber weiterhin zu einem vollen Zeichendurchlauf der sichtbaren Kacheln.
Das ist die Basislast, gegen die alle Budgets in Abschnitt 13 gerechnet werden.

### Ablauf pro Frame

```text
Update:
  Eingabe einlesen, Gesten aufloesen, Animationen taktieren
  gepostete Worker-Ergebnisse annehmen (Generation pruefen)
  falls Build-Invalidierung: betroffene Scopes neu bauen, reconcilen
  falls Layout-Invalidierung: Measure und Arrange
  Upload-Budget planen

Draw:
  Display-Liste der sichtbaren Nodes erzeugen bzw. wiederverwenden
  Material-Passes (siehe Abschnitt 8)
  Zeichenbefehle absetzen
```

Build und Layout laufen ausschliesslich in `Update`, nie in `Draw`. Uploads
werden pro tatsaechlich gezeichnetem Frame budgetiert, nicht pro `Update`.

### Idle-Verhalten

Ohne Aenderung und ohne laufende Animation zeichnet Gift eine statische Szene
weiterhin 60-mal pro Sekunde, weil Ebitengine das so vorgibt. Fuer Pi-Betrieb
ist das relevant: Dauerlast erzeugt Waerme und damit Throttling. Gegenmassnahme
im ersten Aufschlag ist `ebiten.SetTPS` samt reduzierter Zielrate im Idle als
optionale App-Politik, nicht ein eigener Praesentationspfad. Echtes
On-Demand-Rendering ist **kein** Bestandteil dieses Plans.

Praezisierung aus WU-D, in laufendem Code geprueft: `SetTPS` regelt
ausschliesslich die `Update`-Rate. Die `Draw`-Rate gibt das Display vor. Ein Pi
an 60 Hz bekommt mit `IdleTPS=10` weiterhin 60 `Draw`-Aufrufe je Sekunde. Die
Idle-Politik spart also Build, Layout und Eingabeverarbeitung, **nicht** die
Fuellrate. Das ist dieselbe Trennung wie bei der Invalidierung oben.

Ebitengine hat neben `Update` und `Draw` einen dritten Callback `Layout`. Er
ist die einzige Stelle, an der die Viewportgroesse vor dem ersten `Update`
bekannt ist. Das Backend bezieht sie von dort.

## 7. Layout, Text und Eingabe

```text
Deklaration bei relevanter Aenderung
  -> keyed Reconciliation / retained Nodes
  -> Measure und Arrange bei Layout-Invalidierung
  -> Display-Liste, Clip- und Transformdaten
  -> Backend-Ressourcen und Ausgabe
```

### Overflow-Modell

Nachtrag aus Review-Gate 2. Der urspruengliche Plan hat die Frage "der Inhalt
passt nicht" nicht beantwortet. WU-C hat sie stillschweigend beantwortet, und
zwar falsch: ein Stack hat spaeteren Kindern den verbleibenden Platz als Maximum
gegeben, diese sind auf Hoehe 0 kollabiert, ihre eigenen Kinder wurden aber
weiterhin an ihren echten Positionen gezeichnet und lagen uebereinander. Bei
40 Zeilen in einem begrenzten Viewport kollabierten 30 und stapelten sich in
einem 120-Pixel-Band. Das ist die eine Kombination, die weder ehrlich noch
sicher ist.

Verbindlich gilt ab sofort:

1. **Ein Stack misst unflexible Kinder mit unbegrenzter Hauptachse.** Er
   verteilt keinen Restplatz an sie und verknappt sie nicht der Reihe nach. Die
   Querachse bleibt begrenzt. Damit haengt die Groesse eines Kindes nicht davon
   ab, wie viele Geschwister vor ihm stehen.
2. **Flexible Kinder bekommen den Rest**, tight auf der Hauptachse, anteilig
   nach `Flex`. Ist kein Rest da, bekommen sie 0.
3. **Overflow ist erlaubt und sichtbar.** Ueberschreitet die Summe aus Kindern
   und Gaps den verfuegbaren Platz, behalten die Kinder ihre ehrlichen Groessen
   und Positionen. Der Stack meldet nach oben die von den Constraints erlaubte
   Groesse, aber der Ueberstand wird als Zahl gefuehrt und ist in `Diagnostics`
   sichtbar. Unter `giftdebug` gibt es zusaetzlich eine Diagnose mit Knoten und
   Ueberstand.
4. **Es wird nicht automatisch geclippt.** Wer Overflow abschneiden will, setzt
   `Clip(true)`. Stillschweigendes Clippen wuerde denselben Fehler verstecken,
   den Punkt 3 sichtbar machen soll.
5. Das deckt sich mit dem bereits dokumentierten Vertrag von `gift.Layouter`,
   dass eine constraint-verletzende Groesse unveraendert durchgereicht und nicht
   stillschweigend geklemmt wird. Die bisherige Implementierung hat genau dagegen
   verstossen.

Folgeregel fuer `ui.Box`: ein `Box` ist auf jeder **begrenzten** Achse gierig.
Weil ein Stack die Hauptachse nach Regel 1 unbegrenzt misst, kollabiert ein
`Box` ohne `Frame` oder `Flex` in einem Stack auf der Hauptachse und fuellt die
Querachse. In einem `ZStack` sind beide Achsen begrenzt, also fuellt er beide.
Das ist genau das Verhalten, das die Godocs beider Stellen ohnehin behaupten.

Erste Layoutregeln: numerische logische Pixel, Min-/Ideal-/Max-Groessen,
Padding, Gap, Alignment und Spacer. Text wird mit begrenzter Breite gemessen;
Zeilenumbruch und Baselines sind Bestandteil des gemeinsamen Vertrags.
Keine CSS-Strings und keine unterschiedlichen Stack-Algorithmen je Backend.

Nodes und Zeichenoperationen liegen in wiederverwendbaren Slices mit
indexbasierten Handles und Generationen. Die Lebensdauer geliehener Display-
Listen ist definiert: der Backend-Consumer darf sie nicht nach Wiederverwendung
durch den Producer lesen. Backend-eigene Kopien und GPU-Kommandos sind gesondert
zu budgetieren.

Koordinatenraum von Clip und Transform, festgelegt in WU-D: **Clips sind
Device-Space, Transformationen bilden Bounds nach Device-Space ab.**
`List.PushClip` schneidet entlang eines einzigen Stapels, und das ergibt nur in
einem gemeinsamen Raum Sinn. Sollte die Galerie spaeter in gescrolltem Raum
clippen muessen, ist das eine Verhaltensaenderung und vor Schritt 3 zu
entscheiden, kein Implementierungsdetail.

### Textstack

Shaping erfolgt mit `github.com/go-text/typesetting`, derselben Basis, die auch
Ebitengines `text/v2` verwendet. `internal/text` kapselt sie vollstaendig.

Im ersten Aufschlag enthalten:

- Horizontales LTR-Shaping, Kerning, Ligaturen nach Font-Vorgabe.
- Zeilenumbruch an Wortgrenzen nach UAX 14 in der von typesetting gelieferten Form.
- Shaping-Cache mit Schluessel aus Text, Font, Groesse und Breitenbeschraenkung.
- Glyph-Atlas im Backend mit Eviction nach Bytes und Verwendungsalter.
- Ganzzahlige Baseline-Positionierung; kein Subpixel-Positioning.

Bewusst nicht enthalten: Bidi und RTL, vertikale Schrift, automatische
Fallback-Fontketten ueber mehrere Schriften, Hinting-Varianten, Texteditor, IME.
Die Fallback-Kette ist die wahrscheinlichste erste Erweiterung nach dem MVP;
die API von `internal/text` wird dafuer offen gehalten, aber nicht vorgebaut.

Shaping ist erfahrungsgemaess der groesste Einzelposten in Schritt 2. Er wird
deshalb dort getrennt ausgewiesen.

### Eingabe

Eingabe, Clip und Hit-Testing verwenden dieselben Koordinatentransformationen.

- Maus: Hover, Pressed, Pointer-Capture, Wheel-Scrolling.
- Tastatur: Fokusreihenfolge, Disabled, Aktivierung per Space/Enter,
  Pfeilnavigation in der Galerie.
- Touch: Tap, Long-Press, Drag-Scroll und kinetisches Scrollen mit Reibung.
  Touch nachtraeglich einzubauen waere teuer, weil es die Pointer-Capture- und
  Scroll-Semantik beruehrt.

  **Korrigiert nach WU-H.** Die urspruengliche Begruendung lautete zusaetzlich,
  die Zielhardware sei typischerweise ein Pi-Display. Das ist fuer den
  Desktop-Backend falsch und in der Quelle geprueft: Ebitengine dokumentiert an
  `AppendTouchIDs` selbst "AppendTouchIDs always does nothing on desktops".
  Unter Raspberry Pi OS mit X11/XWayland - der in Abschnitt 1 festgelegten
  Plattform - kommt ein Touchscreen als Maus an. Der Touch-Pfad ist real und
  getestet, wird aber von Android- und iOS-Builds ausgeuebt, nicht vom Pi. Das
  Architekturargument traegt, das Hardwareargument nicht.

  Ebitengine hat ausserdem **keine Tastenwiederholung**. Die Suche im
  gepinnten Modul findet `Repeat` nur im Gamepad-Code. Das Naechstliegende ist
  `inpututil.KeyPressDuration`, das Ticks zaehlt; Anfangsverzoegerung und Rate
  muessten darauf aufgebaut werden. Fuer den ersten Aufschlag ist das ohne
  Belang, weil Space/Enter und Tab auf der Flanke ausloesen. Ein Texteditor
  braeuchte es, und der ist in Abschnitt 14 ausgeschlossen.

Ein gemeinsames Pointer-Modell abstrahiert Maus und Touch; Touch-Ereignisse
erzeugen keine synthetischen Hover-Zustaende. Multitouch beschraenkt sich auf
die Erkennung und Verwerfung zusaetzlicher Finger. Pinch-Zoom, Rotation und
vollstaendige native Accessibility-Bridges sind nicht Teil des MVP.

**Nachtrag Abschnitt 26.** Multitouch ist jetzt opt-in pro Knoten
(`Element.MultiTouch`, wie `isMultipleTouchEnabled` bei UIKit): weitere Finger
erreichen nur einen Knoten, der sie verlangt, alle anderen werden weiter
verworfen und gezaehlt. Die Begruendung "unter X11 kommt Touch als Maus an"
gilt nicht mehr, weil das Backend den Touchscreen unter Linux direkt liest.

## 8. Border, Shadow und Glass

Effekte sind rendererneutrale Deklarationen und keine Ebitengine-Shader im
Anwendungscode. Die Schreibweise soll beispielsweise so aussehen:

```go
ui.VStack(
    ui.Text("Library").FontSize(24),
    ui.Button(ui.Text("Import"), importPhotos),
).
    Gap(12).
    Padding(20).
    Background(ui.Glass().Quality(ui.Adaptive)).
    Border(ui.Border{Width: 1, Color: ui.RGBA(255, 255, 255, 90)}).
    CornerRadius(18).
    Shadow(ui.Shadow{Blur: 16, OffsetY: 4, Color: ui.RGBA(0, 0, 0, 70)})
```

### Semantik

- Zunaechst benannte Style-Felder mit definierter Zeichenreihenfolge:
  Shadow, Hintergrund/Material, Inhalt, Border. Wiederholtes Setzen ersetzt den
  jeweiligen Style-Wert. Keine Behauptung identischer SwiftUI-Modifier-Semantik.
- Border liegt innerhalb der Bounds und aendert das Layout nicht.
- CornerRadius bestimmt die Hintergrund-/Borderform; Content-Clipping wird
  explizit eingeschaltet. Ein Glass-Backdrop wird an seiner Materialform geclippt.
  Ein Bild traegt seine Rundung selbst: `render.OpImage` rundet seine Bounds
  mit derselben Kantenglaettung wie ein gerundetes Rechteck, und ein
  Cover-Zuschnitt ist `render.ImageCover` statt eines Clips. Ein formgenauer
  Clip fuer beliebige Kinder bleibt offen; der Clip-Stapel kennt nur Rechtecke.
- Shadow erweitert die Paint-Bounds, aber nicht Layout oder Hit-Area.
  Eltern-Clips gelten auch fuer den Schatten.
- Farben und Alpha-Konventionen werden an der Backend-Grenze klar festgelegt;
  Ebitengine erwartet premultipliziertes RGBA fuer Pixel-Uploads.

### Warum Glass mehrere Passes braucht

Die naheliegende Frage lautet, warum ein einziger Shader nicht genuegt. Zwei
unabhaengige Gruende:

1. **Kein Framebuffer-Read.** Ein Fragment-Shader kann das Renderziel, in das er
   schreibt, nicht gleichzeitig lesen. GL ES und Kage bieten weder programmierbares
   Blending noch `framebuffer_fetch`. Der Hintergrund muss als samplebare Textur
   vorliegen. Das erzwingt mindestens ein separates Render-Target und ist der
   eigentliche Grund fuer den Mehraufwand, unabhaengig vom Blur.
2. **Blur ist eine weite Faltung.** Ein Gauss mit Radius 16 braucht 33 Taps,
   separiert 2x33. Bei 1080p ist das auf VideoCore VI nicht bezahlbar.

Grund 2 laesst sich weitgehend aufloesen: **Downsampling ist der Blur.** Bei
1/8 Aufloesung wirkt ein 4-Tap-Kernel wie Radius 24 im Vollbild. Mit Dual-Kawase
bleibt die Kette auf die **Materialregion** begrenzt statt auf den Bildschirm.
Fuer ein 1920x200-Panel sind das rund 0,6 MPixel statt 66 Taps auf 0,38 MPixel.

Zwei Korrekturen aus WU-S:

- **"Unter 1,5x" ist arithmetisch unerreichbar** und widersprach dem eigenen
  Rechenbeispiel oben. Die Down-Kette schreibt 1/4 + 1/16 + 1/64, die Up-Kette
  dasselbe rueckwaerts **plus die volle Region**. Bei drei Stufen, was dem
  Standardradius entspricht, sind das 0,33 + 1,31 = **1,64x der Region**. Die
  genannten 0,6 MPixel auf 0,384 MPixel Region sind selbst 1,56x. Verbindlich
  ist die Arithmetik, nicht der Satz. Mit Kopie und Composite kostet das ganze
  Material rund 3,6x die Region.
- **Ebitengine filtert fuer Kage-Shader immer nearest.** `DrawTrianglesShaderOptions`
  hat kein Filter-Feld, und `internal/graphicsdriver/opengl/context.go:232`
  setzt `GL_NEAREST` fest; lineare Filterung wird nur in den eingebauten Shader
  hineingeneriert. "Downsampling ist der Blur" stuetzt sich aber auf die
  bilineare Mittelung, die ein eigener Shader damit nicht bekommt. Ein
  lehrbuchmaessiger 5-Tap-Down-Pass verwirft gegen einen Nearest-Sampler die
  Haelfte der Quelle und kriecht, sobald der Inhalt scrollt. Down- und Up-Pass
  muessen die Mittelung selbst bilden und kosten deshalb acht Fetches statt
  fuenf.

Grund 1 laesst sich nicht aufloesen, aber auf genau ein Extra-Target begrenzen:
kopiert wird nur die Materialregion.

**Korrektur aus WU-S, in der Quelle geprueft.** Der letzte Satz stimmt so nicht.
Ebitengine laesst den Screen gar nicht als Shader-Quelle zu:
`internal/atlas/image.go:732` panickt mit "atlas: a screen image cannot be
created as a source". Die Regionskopie braucht also eine Quelle, die es erst
zu erzeugen gilt. Gift rendert einen Frame, der ein Material enthaelt, in ein
bildschirmgrosses Offscreen und blittet es. Das kostet **ein
bildschirmgrosses Target, ein Clear und ein Blit je Frame**, und zwar nur
solange ein Material sichtbar ist. Abschnitt 11s "Keine Vollbild-Textur pro
Widget" gilt weiterhin - es ist eine je Fenster, nicht je Widget -, aber das
Kostenmodell dieses Abschnitts war zu guenstig und ist hiermit korrigiert.

### Die zwei Qualitaetsstufen

**Reduced, Standard:** kein Blur. Tint, Fresnel-artige Kantenaufhellung,
Specular-Highlight und eine leichte, normalenbasierte Brechungsverschiebung auf
dem ungeblurrten Hintergrund. Das ist der Default auf Pi 4.

**Korrektur aus WU-S: "ein einziger Shader-Pass, kein Extra-Target" war
widerspruechlich.** Die Brechung tastet den Hintergrund ab, und das setzt
voraus, dass er als Textur vorliegt - was Grund 1 oben selbst feststellt.
Reduced kostet daher eine Regionskopie und einen Composite-Pass. Ohne Brechung
waere es ein Pass, saehe aber nicht nach Glas aus.

Und zur Wirkung, ehrlicher als die Vorgaenger-Revision: Reduced liest sich als
Glas, **weil sich der Hintergrund am Rand biegt**, nicht wegen des Tints. Ueber
einem flachen Hintergrund ist es ein leicht getoentes Rechteck mit hellen
Kanten, weil nichts da ist, was sich biegen koennte. Das behebt kein Shader.
Die Formulierung "optisch ueberraschend nah an Glas" wird auf diesen Befund
zurueckgenommen.

**Full, experimentell:** Regionskopie, Dual-Kawase-Kette auf der Region,
Composite-Pass mit Tint, Brechung, Highlight und Grain. Drei Stufen, alle auf die
Materialregion begrenzt.

| Effekt | Erster Ansatz | Begrenzung |
| --- | --- | --- |
| Border / Radius | Analytische Geometrie im gemeinsamen Shape-Shader | Kein Offscreen-Bild pro Widget |
| Shadow | Wiederverwendbare, gecachte Formmaske; Blur nur bei Form-/Parameterwechsel | Cache nach Bytes, Schattenumfang und Blur-Radius begrenzen |
| Glass Reduced | Regionskopie + Composite-Pass | Kein echter Hintergrund-Blur |
| Glass Full | Regionskopie + Dual-Kawase + Composite | Experimentell, Flaechen- und Speicherbudget je Frame |

Die Display-Liste muss Materialregionen, Z-Reihenfolge und
Hintergrundabhaengigkeiten ausdruecken. Das Backend erzeugt die Zwischenziele;
kein `ReadPixels` und keine zyklischen Texturabhaengigkeiten.

Der Backdrop enthaelt nur vorher gezeichnete Inhalte, nicht das Material selbst
oder seine Kinder. Beim Scrollen darunter wird er dirty. Ein statischer
Glasrahmen bedeutet deshalb nicht, dass sein Blur wiederverwendbar ist.

### Adaptive ist messungsbasiert

Da Ebitengine keine Capabilities exponiert, kann `Adaptive` nicht
geraetebasiert entscheiden. Es ist eine **messungsbasierte Politik**: ein
gleitendes Fenster der Frametimes und des Materialflaechenbudgets entscheidet
zwischen Full und Reduced, mit Hysterese und einer Mindesthaltedauer je Stufe,
damit kein Flackern entsteht. Die effektive Stufe ist in der Diagnostik sichtbar.
Anwendungen koennen eine Stufe fixieren; fuer vergleichbare Messungen ist das
verpflichtend.

Im ersten Beispiel: ein Glass-Panel ueber scrollender Galerie. Kein Blur fuer
jede einzelne Kachel. Kein Anspruch auf eine pixelgenaue Nachbildung von Apples
Liquid Glass; das eigene Material bleibt experimentell.

## 9. Assets und automatische Bildoptimierung

```go
type Source interface {
    Metadata() Metadata
    Open(context.Context) (io.ReadCloser, error)
}

type Metadata struct {
    ID       ID
    Revision string
    Width    uint32
    Height   uint32
    MIMEType string
}
```

Metadata ist nicht blockierend; unbekannte Felder bleiben leer. Bekannte
Abmessungen beziehen sich auf die orientierte Darstellung. Open liefert einen
frischen Reader; Gift schliesst ihn. Der Reader muss nicht seekbar sein.

`asset.File(path)` und `asset.HTTP(url)` konstruieren Quellen ohne blockierende
I/O. Vor dem Probing gilt: die `ID` wird aus dem bereinigten absoluten Pfad
beziehungsweise der normalisierten URL gebildet, die `Revision` bleibt leer und
wird nach dem Probing aus mtime und Groesse beziehungsweise aus ETag oder
Last-Modified gesetzt. Eine leere Revision bedeutet "noch nicht validiert", nicht
"unveraenderlich". Die Anwendung kann eigene Asset-Objekte liefern. Vorhandene
Provider-Thumbnails koennen spaeter ueber eine optionale Erweiterung genutzt werden.

Eine app-weite Pipeline dedupliziert Requests und verwaltet:

1. Metadaten-Probing und Validierung der Quelle.
2. Priorisierte, bytebegrenzte Fetch-/Decode-Auftraege.
3. Orientierung und Thumbnail-Erzeugung in wenigen Pixelgroessen mit Hysterese.
4. Persistenten Thumbnail-Cache mit konfigurierbarem Verzeichnis und Budget.
5. Begrenzten CPU-Pixelcache und eine begrenzte Ready-Queue.
6. Upload-Admission und explizit freigegebene Backend-Ressourcen.

Sichtbare Bilder haben Vorrang vor richtungsabhaengigem Prefetch. Abgebrochene
Arbeit darf die aktuelle Ansicht nicht ueberschreiben. Content-Version,
Request-Generation und Tile-/Texture-Slot-Generation sind getrennte Konzepte.

Cache-Keys enthalten Revision, Groesse, Orientierung und Verarbeitungsversion.
Dateiquellen werden neu validiert, HTTP nutzt verfuegbare Validatoren und eine
definierte Freshness-Policy. Ohne Validator ist eine URL keine ewige Revision.
Authentifizierte Quellen brauchen getrennte Cache-Namespaces; Zugangsdaten
gehoeren nicht in Dateinamen oder Diagnoseausgaben. Disk-Caching ist abschaltbar.

Jeder Pipelineabschnitt hat ein Bytebudget. Ein Channel-Limit allein genuegt
nicht. Decode-Arbeit reserviert Speicher nach Bildabmessungen und Codec-Risiko,
nicht nach der spaeteren Thumbnailgroesse. Begrenzte komprimierte Eingabedaten,
Pixelgrenzen, Timeouts und Fehler-/Retry-Zustaende gehoeren zum ersten Prototyp.

Die Standarddecoder sind nicht beliebig abbrechbar und allokieren. CPU-Decoding
wird daher nicht als GC-frei bezeichnet. Ein Kontextabbruch verhindert weitere
Arbeit und die Veroeffentlichung veralteter Ergebnisse, kann aber bereits laufende
Codec-Berechnungen nicht generell sofort stoppen.

## 10. Galerie und grosse Collections

```go
func Gallery(ctx *gift.Context, photos *asset.Collection) gift.View {
    return ui.ImageGallery(photos).
        Layout(ui.Masonry().MinColumnWidth(240).Gap(8)).
        OnSelect(func(id asset.ID) {
            // Detailansicht oeffnen.
        })
}
```

**Korrektur aus WU-N: die obige Skizze ist so nicht baubar.** `ui.ImageGallery(photos)`
unterstellt, dass die Galerie aus einer View-Konstruktion entsteht. Ein
View-Wert wird aber bei jedem Build weggeworfen, und was ueberleben muss, ist
der Index ueber 100.000 Eintraege samt Tile-Bindungen - 2,4 MB, deren
Neuaufbau je Build O(N) waere. Richtig ist
`ui.ImageGallery(ui.NewGallery(photos))`: das Galerieobjekt gehoert der
Anwendung und ist langlebig, die View ist die kurzlebige Deklaration darauf.
Nebeneffekt: die dauerhafte Selektion liegt damit automatisch beim
Collection-Owner, wie Abschnitt 5 es verlangt.

**Tiles werden gepoolt, nicht ge- und entmountet.** Scrollen bindet Slots eines
positionsbasierten Pools im Layout um, statt Knoten zu mounten. Das ist nicht
nur billiger, es macht den in Abschnitt 13 geforderten Test
"keine falschen Bilder nach Tile-Recycling" ueberhaupt erst moeglich: eine
Umsetzung, die mountet und entmountet, recycelt nichts, und der benannte
Fehlerfall kann dort gar nicht auftreten. Preis, ehrlich benannt: Scrollen
loest ein Relayout der Galerie aus, wo ein gewoehnlicher Scroller nur neu
zeichnet. Deshalb ist das Verhalten per `ScrollSpec.Virtual` opt-in und faellt
`ui.ScrollView` nicht zur Last.

**Der Runtime-Vertrag wurde dafuer erweitert.** Virtualisierung war mit der
bestehenden `gift`-API nicht ausdrueckbar. Neu, Stand nach WU-O:
`ScrollSpec.Virtual`, `LayoutContext.RequestLayout`, `RequestBuild`,
`AnchorScroll`, `Invalidator`, `Node`, `Pass` und `gift.ScrollInteractor`.
Das ist die Naht, die jeder virtualisierende Container braucht, und keine
Galerie-Spezialitaet - aber es ist eine echte Verbreiterung des Vertrags und
gehoert deshalb hier vermerkt.

Zwei Einschraenkungen dazu, aus Review-Gate 4 und bewusst offengelassen:

- `AnchorScroll` (frueher `SetScrollOffset`) schreibt waehrend des Layouts ohne
  Invalidierung. Das ist nur solange gefahrlos, wie nichts stromabwaerts den
  Offset bereits gelesen hat. Statt sich auf Disziplin zu verlassen, panickt
  die Methode jetzt, sobald der Layouter schon ein Kind gemessen hat - die
  Bedingung ist damit erzwungen und nicht bloss dokumentiert.
- `ScrollSpec.Virtual` ist als Eigenschaft des Scrollens benannt, ist aber
  eine Eigenschaft des *Layouters*: es bedeutet nur "markiere Layout statt
  Paint". Es gibt genau einen Konsumenten und keinen zweiten plausiblen, der
  nicht ebenfalls eine virtualisierte Sammlung waere. Es bleibt vorerst, gilt
  aber nicht als abgeschlossener Teil der oeffentlichen Flaeche.

ImageGallery besitzt seinen Scrollbereich und verwendet denselben Bildservice
wie `ui.Image(source)`. Sie ist eine Komposition ueber einem internen lazy
Grid-/Viewport-Kern, kein eigener Backend-Zeichenbefehl.

Die Collection liefert geordnete, stabile IDs, Revisionen und Metadatenzugriff
ohne I/O im Frame. Strukturupdates werden versioniert publiziert. Es braucht
keinen State und keinen View pro Katalogeintrag. Die konkrete Collection-API
wird mit den ersten File-/HTTP-Beispielen festgelegt, nicht mit einer Datenbank
oder einem Dateisystem-Scanner gleichgesetzt.

- Masonry: feste Spaltenbreite, variable Hoehe, Einfuegen in die kuerzeste Spalte.
- Justified/Brick: gemeinsame Zeilenhoehe, variable Breiten und gefuellte Zeilen.
  Beide Layouts sind Teil des Galerie-Aufschlags; Masonry wird zuerst umgesetzt.
- Globale Layoutmetadaten duerfen O(N) Speicher brauchen. Sichtbare Nodes,
  Requests und Texturen bleiben durch Viewport und Budgets begrenzt.
- Pro Spalte beziehungsweise Zeile werden sichtbare Intervalle binaer gesucht.
  Der Scrollpfad durchsucht nicht alle 100.000 Eintraege.

  Praezisierung aus WU-M: die Abfrage ist **nicht** O(log N + k), und das kann
  sie bei Masonry auch nicht sein. Eine Suche je Spalte ergibt
  O(c · log(N/c) + k), wobei c eine Konstante des Viewports ist und nicht von
  N abhaengt. Gemessen bei hundertfachem N: Bruteforce 96-fach, Masonry
  4,2-fach, Justified 1,7-fach. Der Rest ueber dem reinen log-Term sind
  Cache-Misses auf einem 2,4-MB-Array. In absoluten Zahlen kostet die Abfrage
  bei 100.000 Eintraegen 1,2 µs (Masonry) beziehungsweise 0,2 µs (Justified)
  von 16,67 ms. Sollte das je stoeren, ist der Hebel ein zusammenhaengendes
  `y`-Array je Spalte, nicht ein anderer Algorithmus.
- Die Abfrage ist nur deshalb allokationsfrei, weil sie an ein Slice des
  Aufrufers anhaengt. Das ist ein Vertrag **an den Aufrufer** und muss bis in
  die Galerie durchgehalten werden.
- Initiales Layout, Sortierung und Spaltenwechsel duerfen O(N) Arbeit benoetigen;
  sie werden ausserhalb des Frame-Hotpaths oder inkrementell berechnet und
  versioniert uebernommen. Ergebnisse veralteter Layouts werden verworfen.
- Fehlende Abmessungen verwenden vorlaeufige Seitenverhaeltnisse. Korrekturen
  werden gebuendelt; stabile Bild-ID plus lokaler Offset erhalten den Scrollanker.

  Praezisierung aus WU-M: der Anker ist **geteilt**. Der lokale Offset lebt im
  Layoutindex, die stabile Bild-ID in der Collection. Der Index fuehrt bewusst
  keine IDs mit: das kostete acht Byte je Eintrag plus eine ID-nach-Position-
  Abbildung, und die Collection besitzt beides ohnehin. Beim Resize und bei
  Korrekturbuendeln genuegt der Offset allein; nur eine Umsortierung braucht
  zusaetzlich die ID.

  Ausserdem offen gelassen und jetzt entschieden: ein Korrekturbuendel
  verschiebt das bereits uebernommene Layout **nicht**. Wann der Inhalt
  nachrueckt, ist eine Ankerentscheidung und gehoert der Galerie. Sonst
  ruckelte der Viewport mitten im Frame, ohne dass vorher ein Anker genommen
  wurde.
- Sehr grosse Dokumentpositionen werden erst nach Abzug des Viewport-Ursprungs
  in float32-GPU-Koordinaten konvertiert.
- Schnelle Spruenge zeigen Platzhalter, statt auf Laden oder Decode zu warten.
- Selektion und Tastaturnavigation folgen stabilen IDs und der logischen
  Collection-Reihenfolge, nicht dem zufaelligen Speicherplatz einer Kachel.

100.000 RGBA-Thumbnails mit 256x256 Pixeln benoetigen etwa 24,4 GiB reine
Pixeldaten; 256 solcher Thumbnails etwa 64 MiB. Nur der begrenzte Arbeitsbestand
darf resident sein. Ein Beispielindex mit 32 Byte pro Eintrag benoetigt dagegen
bei 100.000 Eintraegen rund 3,1 MiB, ohne weitere Metadaten und Indizes.

## 11. Performance-Vertrag und bekannte Risiken

Das Ziel lautet: keine laufenden Heap-Allokationen im aufgewaermten Gift-Pfad fuer
unveraenderten Bildbestand und reine Scroll-/Transform-Updates.

Praezisierung, damit der Vertrag pruefbar bleibt. Er gilt fuer den Frame-Pfad
**ohne Build**: Eingabeverarbeitung, Indexsuche, Transform-Patch, Erzeugung der
Display-Liste und Absetzen der Zeichenbefehle. Ausdruecklich **nicht** erfasst,
sondern getrennt gemessen:

- Build. `ui.VStack(a, b, c)` alloziert per Definition das variadische Slice und
  boxt die Kinder in View-Interfaces. Das ist gewollt und deshalb ist Build
  invalidierungsgesteuert, nicht allokationsfrei.
- Neu sichtbare Tiles, Bild-Decoding, Thumbnail-Erzeugung.
- Backend-interne Allokationen von Ebitengine.
- **Shaping-Cache-Misses.** Praezisierung aus WU-F. Textmessung findet im
  Layout statt, und Layout ist Teil des Vertrags. Der Vertrag gilt aber nur
  fuer bereits geshapten Text: ein Cache-Hit ist mit 0 B/op gemessen, ein Miss
  alloziert rund 5 KB in harfbuzz und laesst sich ohne eigenen Shaper nicht
  vermeiden. Der Vertrag lautet also genau: **Layout ist allokationsfrei fuer
  Text, den es schon gesehen hat.**

  Das ist kein Wortspiel, sondern eine Abnahmebedingung. Ein Label, das sich
  aendert, ist ein Build und damit ohnehin ausgenommen. Eine Beschriftung, die
  sich ohne Rebuild aendert, oder eine Galerie, die staendig neue Bildtitel in
  den Viewport scrollt, verfehlt den Vertrag dagegen in jedem Frame.

  Stand nach WU-N: **dieses Messszenario hat noch keinen Gegenstand.** Die
  Galerie zeichnet bewusst keine Kacheltitel, gerade weil ein Titel je Kachel
  den Vertrag in jedem Frame brechen wuerde. Die Identitaet einer Kachel ist
  stattdessen ueber `Gallery.Bindings` abfragbar. Sobald Kacheltitel dazukommen
  - sei es in Schritt 4 oder spaeter - muss die Messung zusammen mit ihnen
  kommen und nicht danach.

  **Stand nach WU-AK: das Messszenario hat einen Gegenstand, und der Befund
  ist schaerfer als die Praezisierung oben.** `ui.List` ist die erste
  Komponente, die genug verschiedene Absaetze gleichzeitig zeichnet, um das
  Budget des prozessweiten Shapers zu ueberschreiten
  (`internal/text.DefaultMaxBytes`, ein Mebibyte, rund 1500 kurze Absaetze).
  Der Vertrag faellt dann nicht je Aenderung aus, sondern ganz: gift verwirft
  beim Zeichnen nichts, also fragt jeder sichtbare Absatz in jedem Frame den
  Shaper. Ein Absatz zu viel, und die LRU verdraengt Eintraege, die derselbe
  Frame gleich wieder braucht — die Szene verfehlt den Cache danach bei
  **allen** Absaetzen, in **jedem** Frame, auch wenn sich nichts geaendert
  hat. Gemessen: 600 Zeilen mit je zwei eigenen Beschriftungen kosten 0
  Allokationen je Ruheframe, 800 Zeilen 48 800.

  Drei Eigenschaften machen das gefaehrlicher als eine Komponentengrenze.
  Es ist eine Eigenschaft der **Szene** und nicht eines Widgets, betrifft
  also jeden kuenftigen Stapel von Beschriftungen, jede Tabelle und jede
  Protokollansicht. Es **skaliert nicht mit der CPU**, ein schnelleres Geraet
  verschiebt die Kante also nicht. Und **nichts meldet es**: das einzige
  Symptom ist ein langsames Geraet. Die Erklaerung gehoert deshalb nach
  `internal/text` und zu `ui.TextView`, wo ein Anwendungsautor sie findet,
  und nicht in die Godoc der Komponente, an der sie zufaellig auffiel.

Kein globales GC-Abschalten, keine unsafe-Arena als Ausgangspunkt.

- Ebitengine 2.10.1 baut auf Desktop ohne CGO; Linux braucht weiterhin native
  Laufzeitbibliotheken, Display-Server und einen funktionierenden Grafiktreiber.
- Der OpenGL-Uploadpfad kann glFinish vor Pixel-Updates ausfuehren. Hintergrund-
  Decoding allein garantiert daher keine ruckelfreien Uploads.
- Uploads erhalten ein Budget pro gezeichnetem Frame, nicht pro Update-Aufruf.
  Ebitengine kann mehrere Updates vor einem Draw ausfuehren.
- CPU-Zeit am Upload-Aufruf ist wegen interner Queues kein GPU-Zeitmass.
- Zunaechst automatischer Ebitengine-Atlas und explizites Deallocate bei Eviction.
  Logische Pixelbytes sind kein exaktes GPU-Budget: Padding, Fragmentierung,
  Atlaswachstum, Zwischenziele und Staging brauchen zusaetzlichen Speicher.
- Falls noetig, wird ein begrenzter Pool eigener Atlas-Seiten verglichen.
  Keine vorsorgliche eigene Atlas-Engine ohne Messung.
- Keine Vollbild-Textur pro Widget, kein GPU-Readback im Framepfad, kein globales
  Umsortieren transparenter Inhalte nur zur Verringerung von Draw Calls.
  **Korrigiert nach WU-S.** Es gibt zwei zugelassene Ausnahmen, nicht eine.
  Die Regionskopie aus Abschnitt 8 ist auf die Materialregion begrenzt. Dazu
  kommt ein **bildschirmgrosses Szenen-Target**, weil Ebitengine den Screen
  nicht als Shader-Quelle zulaesst und die Backdrop-Quelle deshalb erst
  erzeugt werden muss. Es ist eine Textur **je Fenster**, nicht je Widget, und
  wird nur bezahlt, solange ein Material sichtbar ist - nicht bloss, solange
  eines in der Display-Liste steht. Wer diesen Unterschied nicht erzwingt,
  zahlt bei 1080p acht Megabyte, ein Clear und einen Vollbild-Blit je Frame
  fuer ein Panel, das niemand sieht.
- GOMEMLIMIT begrenzt nicht GPU-/Treiber-/Gesamtprozessspeicher. Gerade beim Pi
  konkurrieren CPU und GPU um gemeinsamen physischen Speicher.
- Vollredraw jedes Frames ist die Basislast. Fuellratenprobleme lassen sich nicht
  durch bessere Invalidierung loesen, sondern nur durch weniger oder kleinere
  ueberlappende Zeichenoperationen.

## 12. Implementierung in pruefbaren Schritten

Die Groessenangaben sind grobe Kalibrierung fuer eine Person, keine Zusagen.
Schritte 1 bis 3 sind zusammen ein vollstaendiges Retained-Mode-Toolkit samt
eigenem Textstack; das ist Personenmonate, keine Sprints.

### Schritt 1: Fundament und Stacks

Ebitengine 2.10.1 pinnen, CGO-freien Desktop-Build und Linux/arm64-Cross-Build
pruefen. View-/Scope-Vertrag, State/Binding, retained Speicher, Frame-Modell aus
Abschnitt 6 und Backend-Vertrag implementieren. VStack, HStack, Spacer, Frame,
Padding und Alignment umsetzen.

Ergebnis: ein Layout-Beispiel mit stabiler Identitaet und rendererunabhaengigen
Layout-/State-Tests. Keine leeren Public-Packages nur zur Vorwegnahme des Plans.

**Go/No-Go vor Schritt 2.** Alle vier Kriterien muessen erfuellt sein:

1. `CGO_ENABLED=0` Build fuer host und linux/arm64 erfolgreich.
2. Fenster laeuft auf Pi 4 mit einer nichttrivialen statischen Stack-Szene
   stabil bei 60 fps.
3. Allokationsbenchmark des Frame-Pfads nach Warmup bei 0 B/op.
4. Layout- und State-Tests laufen ohne Fenster und ohne GPU.

Wird eines verfehlt, wird der Plan revidiert statt fortgesetzt.

### Schritt 2: Text, Button und einfache Effekte

**Zurueckgenommen: das `fwidth`-Risiko.** Die vorherige Revision hat
Screen-Space-Ableitungen im Shape-Shader als "Unbekannten mit der groessten
Varianz" gefuehrt, mit der Begruendung, Ebitengine koenne auf dem Pi auf
GLSL ES 1.00 zurueckfallen, wo `dfdx`/`dfdy` die Erweiterung
`OES_standard_derivatives` verlangen. **Das war falsch und ist in der Quelle
geprueft.** Ebitengine 2.10.1 hat gar keinen ES-1.00-Pfad:
`internal/shaderir/glsl` kennt genau zwei Versionen und emittiert `#version
150` oder `#version 300 es`. In GLSL ES 3.00 sind Ableitungen Kernsprache. Die
Suche nach `ES100`, `#version 100` und `OES_standard_derivatives` im ganzen
Modul liefert nichts.

Der Shader kommt in WU-E trotzdem ohne Ableitungen aus, aber aus anderen
Gruenden, und der damals befuerchtete Ausweichweg war ebenfalls ein Irrtum: es
braucht keinen zusaetzlichen Vertex-Slot und keinen zweiten Shader. Die
Lokal-nach-Device-Skalierung ist auf der CPU bekannt und wird in die fuenf
ohnehin uebertragenen Werte eingerechnet. Danach ist das Distanzfeld in
Device-Pixeln gemessen, die AA-Breite ist konstant 1, und `fwidth` entfaellt.
Das hat nebenbei einen echten Fehler behoben - die Vertex-Polsterung war in
lokalen Einheiten und schnitt unter Verkleinerung die aeussere Haelfte jeder
geglaetteten Kante ab - und die Artefakte an den Knicken des Distanzfeldes
beseitigt.

**Das tatsaechliche Pi-Risiko** ist, ueberhaupt keinen ES-3.0-Kontext zu
bekommen. Das betraefe den gesamten Renderer und nicht nur abgerundete Formen,
und kein Shader-Umbau hilft dagegen. Pi 4 und Pi 5 koennen es mit Mesa v3d;
zu pruefen bleibt es trotzdem, aber als gewoehnlicher Plattformtest und nicht
als vorgezogenes Designrisiko.

Lehre fuers Vorgehen: diese Passage stand drei Revisionen lang im Plan, weil
eine plausible Behauptung eines Agenten ungeprueft uebernommen wurde. Fuer
Aussagen ueber Fremdcode gilt ab sofort dasselbe wie fuer Messwerte - Beleg
aus der Quelle oder sie stehen nicht im Plan.

Groesster Einzelposten des Projekts. Shaping-Anbindung an go-text/typesetting,
Messung, Shaping-Cache, Glyph-Atlas und Eviction. Danach Button-Interaktion,
Fokus und das gemeinsame Pointer-Modell inklusive Touch. Border, Radius und
gecachte Shadows integrieren; Paint-Bounds und Clip-Semantik testen.

Ergebnis: example-counter und erweiterte Layout-Demo, einschliesslich
Tastatur- und Touch-Bedienung. Noch kein Texteditor, kein Bidi, kein
Font-Fallback.

Praezisierung nach Review-Gate 6: die beiden sind **nicht** zwei Beispiele.
Der Counter ist das Beispiel und heisst auch so; die belastbare Layout-Demo
ist `internal/stress` mit `cmd/gift-stress`, wo Parametrisierung der Zweck ist
und headless-Assertions moeglich sind. Ein zweites Schaubeispiel, das nur
Rechtecke zeigt, waere fuer einen Leser wertlos gewesen - das war der
urspruengliche Zustand von `example-layout` und der Grund, es zu ersetzen.

### Schritt 3: Galerie ohne I/O

100.000 synthetische Metadatensaetze, virtuelle Masonry- und anschliessend
Justified-Layouts, Platzhalter, Scrollanker, Selektion, kinetisches Scrollen und
Recycling umsetzen.

Ergebnis: example-gallery kann deterministisch scrollen, springen, umkehren,
resizen und Layouts wechseln. Der reine Scrollpfad ist unabhaengig von N
abgesehen von der Indexsuche.

### Schritt 4: Vollstaendige Image-Pipeline

File-/HTTP-Source, Metadaten, Orientierung, Thumbnail-Erzeugung, Disk-/CPU-/GPU-
Caches, Abbruch und Upload-Budgets integrieren. ui.Image und Galerie teilen
Ressourcen. Zunaechst JPEG und PNG mit dokumentierter Orientierungsbehandlung;
weitere Formate nur ueber klar registrierte Decoder. Kein RAW-/Video-Support.

Ergebnis: example-gallery zeigt reale lokale und HTTP-Bilder, inklusive
Cold-Loading, Fehlern und dauerhaftem Thumbnail-Cache.

### Schritt 5: Glass und integrierter erster Aufschlag

Materialregionen in der Display-Liste, Reduced-Material als
Einzelpass-Shader, danach Full-Material mit Regionskopie und
Dual-Kawase-Kette. Messungsbasierte Adaptive-Politik mit Hysterese.
example-effects zeigt Border, Shadow und ein Glass-Panel ueber der Galerie.

Erst nach diesem Schritt ist der hier vereinbarte erste Aufschlag vollstaendig.
Eine isolierte Counter-Demo gilt nicht als Erfuellung dieses Plans.

## 13. Tests, Budgets und Review-Kriterien

### Paket `gifttest`: Testwerkzeug fuer Anwender

Erweiterung ueber den urspruenglichen Plan hinaus, beauftragt nach Schritt 2.
Dieser Abschnitt regelte bisher nur, wie Gift **sich selbst** testet. `gifttest`
ist das Gegenstueck fuer Anwendungen, die auf Gift aufbauen, im Geist von
Playwright.

- **Headless ist der Normalfall.** Layout, Paint und Assertions laufen auf der
  Display-Liste, ohne GPU und ohne Fenster, also in gewoehnlicher CI mit
  `go test ./...`. Pixelvergleiche sind optional hinter `giftgpu`.
- **Selektoren statt Koordinaten.** `ByText`, `ByKey`, `ByType`, kombinierbar.
  Koordinatengebundene Tests sind genau das, was vermieden werden soll. Dafuer
  traegt `gift.Element` ein `Label`-Feld; das ist bewusst im Runtime-Vertrag
  und nicht in `ui`, weil ein Selektor ueber den ganzen Baum laufen muss und
  eine spaetere Accessibility-Bruecke dieselbe Information braucht. Es kostet
  im Frame-Pfad nichts und ist so gemessen.
- **Deterministische Zeit.** `App.BeginInput(now)` nimmt die Zeit als Parameter,
  also sind Long-Press und spaeter Animationen ohne `time.Sleep` testbar.
- **Fehlermeldungen sind das eigentliche Produkt.** Ein mehrdeutiger Selektor
  nennt alle Treffer mit Bounds, markiert sie im Baumauszug und nennt den
  unterscheidenden Vorfahren - der zugleich die Loesung ist. Ein Null-Treffer
  nennt die tatsaechlich vorhandenen Labels, Keys oder Typen. `Settle` bricht
  eine Endlos-Rebuild-Schleife mit Diagnose ab, statt zu haengen.
- **Golden-Bilder** mit Toleranz 4 je Kanal und **ohne Ausreisser-Budget.** Ein
  Prozentsatz erlaubter Abweichung ist genau der Mechanismus, der eine
  verschobene Form durchwinkt: eine versetzte Kante trifft nur die Pixel entlang
  einer Linie. Geprueft: zwei Pixel Versatz erzeugen 4,1 % abweichende Pixel bei
  maximaler Differenz 255. Bei Fehlschlag werden Ist-Bild und Diff geschrieben
  und benannt, bei Erfolg wieder entfernt.
- **Strukturelle Assertions haben Vorrang vor Bildern.** Ein Golden sagt "das
  hat sich geaendert", nie "das ist falsch", und laeuft im Normalbuild gar
  nicht. Assertions auf der Display-Liste sagen warum.
- **Aktionen pruefen ihr Ziel.** Eine Aktion rechnet sich den Punkt aus den
  Bounds des Knotens aus und steigt zum naechsten interaktiven Vorfahren auf,
  damit ein Test nicht die Interna eines Widgets festschreibt. Danach wird per
  Hit-Test geprueft, **ob der Klick auch dort ankommt**. Review-Gate 3 hat
  belegt, dass ohne diese Pruefung ein Test einen verdeckten Button anklicken
  und trotzdem gruen sein kann. Der bewusste Klick durch etwas hindurch ist
  `ClickAt` mit expliziter Koordinate.

### Bekannte Falle: `t.Parallel` und prozessweiter Zustand

Benannt, nicht behoben, mit Absicht. `internal/text` haelt einen prozessweiten
Shaper samt Shaping-Cache, und `ui.SetDefaultFont` ist prozessweit
veraenderlich. Solange kein Test `t.Parallel` aufruft, ist nichts kaputt; das
Repository enthaelt heute keinen einzigen.

Warum nicht jetzt beheben: ein Mutex saesse auf dem Messpfad, der im Layout
laeuft und damit im 0-B/op-Vertrag aus Abschnitt 11 - und braechte einer
Einfenster-Anwendung nach Abschnitt 1 nichts. Die saubere Loesung ist ein
Shaper je `App`, und die scheitert daran, dass der Layout-Vertrag einem
Layouter ein `*LayoutContext` und keinen Anwendungs-Handle gibt. Das ist eine
Aenderung an `gift.Layouter`, keine Nachbesserung.

Ausloeser zum Beheben: sobald eine zweite `App` im selben Prozess gebraucht
wird, etwa ein Vorschaufenster in Schritt 3. Dann ist es ein
Korrektheitsproblem und kein Testkomfortproblem, und der Shaper je `App` wird
richtig gebaut statt mit einem Lock geflickt. Bis dahin gilt Abschnitt 15:
fuer nebenlaeufige Fehler ist `-race` das verbindliche Werkzeug.

Automatisierte Korrektheitstests:

- State-Key-Isolation, Unmount, geaenderte Abhaengigkeiten und stale Async-Resultate.
- Slice-Ownership-Verletzung wird im Debug-Build erkannt.
- Stack-Constraints, Text-Baselines, Zeilenumbruch, Modifier-Zeichenreihenfolge
  und Paint-Bounds.
- Pointer-Capture, Fokus, Disabled, Scroll-/Clip-transformiertes Hit-Testing,
  Touch-Drag gegen Tap-Abgrenzung.
- Galerieindex gegen eine einfache Vollsuche, inklusive Random-Jumps und Resize.
- Keine falschen Bilder nach Tile-/Slot-Recycling und Quellenrevisionen.
- Bytebudgets und Freigabe bei Fehler, Abbruch, Queue-Saettigung und Shutdown.
- HTTP-Validatoren, defekte/zu grosse Bilder, unbekannte Abmessungen und Orientierung.
- Shadow-/Glass-Invalidierung bei bewegtem Hintergrund; Full-/Reduced-Fallback
  inklusive Hysterese ohne Flackern.

Build-/Benchmark-Pruefungen:

- go test und go vet fuer die implementierten Packages; Race-Tests fuer CPU-Pipeline.
- CGO_ENABLED=0 fuer lokalen Desktop und Linux/arm64-Cross-Build.
- Tests des Kerns ohne Fenster oder GPU; Renderer-Tests separat mit Grafik-Kontext.
- Allokationsbenchmarks nach Warmup fuer Scrollen, Indexsuche und Transformationen.
- Allokationsbenchmark des Frame-Pfads mit aktivem Debug-Level-Logger: 0 B/op.

### Abnahmeschwellen

Referenz ist Pi 4, Raspberry Pi OS 64-Bit, 1920x1080 bei 60 Hz, fixierte
Qualitaetsstufe, ohne Throttling. Durchschnitts-FPS ist kein Kriterium.

Definition "verpasstes Intervall", festgelegt in WU-D. Das nominale Intervall
bei 60 Hz ist 16,667 ms. Ein reales Display trifft das nie exakt, und ein
strikter Vergleich gegen 16,67 ms hat in einer sauber getakteten Messung
50 % der Frames als verpasst gemeldet. Verbindlich ist deshalb eine Toleranz
von **0,5 ms**: ein Intervall gilt als verpasst, wenn es **17,17 ms**
ueberschreitet. Nominalwert, Toleranz und daraus folgende Schwelle werden in
jeder Messausgabe mitgefuehrt, damit die Zahl nachvollziehbar bleibt.

Ebenfalls verbindlich, ergaenzt in WU-C2, weil beides `missed_ratio`
materiell verschiebt und eine Messung sonst nicht zwischen Laeufen
vergleichbar ist:

- **Aufwaermen.** Die ersten 60 Intervalle werden verworfen. Das Oeffnen des
  Fensters erzeugt auf der Referenzmaschine ein Intervall von 123 bis 148 ms;
  bei 4096 Ringplaetzen kann ein 60-Sekunden-Szenario diesen Ausreisser nie
  verdraengen. Die Zahl ist auf der Zielhardware einmal nachzumessen, dort ist
  das Aufwaermen vermutlich laenger.
- **Sub-Frame-Intervalle.** Intervalle unter 1 ms sind zwei `Draw`-Callbacks
  direkt hintereinander, keine zwei Praesentationen. Sie werden verworfen und
  **getrennt gezaehlt**. Stilles Verwerfen waere derselbe leise Optimismus wie
  eine falsch gerundete Perzentile.
- Verworfene Aufwaermframes und Sub-Frame-Intervalle stehen als eigene Zahlen
  in jeder Messausgabe.

Perzentile werden nach Nearest Rank gebildet, nicht kaufmaennisch gerundet.
Kaufmaennisches Runden lag in 282 von 900 geprueften Faellen eine Probe zu
niedrig, also systematisch optimistisch genau am Tail, ueber den das Kriterium
entscheidet. `p99,9` ist bei 60 Hz erst ab etwa 1000 Proben aussagekraeftig und
entartet darunter zum Maximum; das ist in der Ausgabe kenntlich zu machen.

| Szenario | Kriterium |
| --- | --- |
| Scroll 60 s, 100k Platzhalter | p99-Frametime < 16,67 ms; < 1 % verpasste Intervalle |
| Scroll 60 s, warme reale Bilder | p99 < 16,67 ms; < 2 % verpasste Intervalle |
| Kalter Cache, Scroll 60 s | p99,9 < 33 ms; keine Stalls > 100 ms |
| Frame-Pfad ohne Build, aufgewaermt | 0 B/op im Allokationsbenchmark |
| Build eines Counter-Scopes | 0 Allokationen im Anteil von gift; siehe unten |
| Glass Reduced ueber Galerie | Zusatzkosten < 1,0 ms je Frame |
| Glass Full ueber Galerie | Zusatzkosten < 4,0 ms je Frame; Materialflaeche <= 25 % des Screens |
| Shadow, 20 sichtbare Instanzen | Zusatzkosten < 0,5 ms je Frame nach Cache-Aufwaermung |
| Langes Scrollen, 10 min | RSS-Plateau; Wachstum < 5 % ueber die letzten 5 min |
| GPU-Bildspeicher, 100k Eintraege | geschaetzt < 256 MiB resident |

Pi 5 wird getrennt gemessen und darf strengere Werte erreichen; er ersetzt die
Pi-4-Abnahme nicht. Auf Pi 4 ist `Glass Full` ausdruecklich als "darf die
Schwelle verfehlen" gekennzeichnet; dann greift Reduced als Default und der
Fehlschlag wird dokumentiert, nicht versteckt.

Korrektur zur Build-Schwelle, belegt in WU-B2. Die urspruengliche Vorgabe
"< 8 Allokationen pro Build" war nicht erreichbar und ist zurueckgenommen. Der
Counter aus Abschnitt 4 hat einen strukturellen Boden von neun Allokationen,
die der Aufrufer erzeugt, bevor gift beteiligt ist: zwei variadische
Kinderslices, fuenf Boxings von Kindwerten in `View` und zwei Closures fuer die
Buttons. Das ist Variante A und deckt sich mit Abschnitt 11, der Build
ausdruecklich vom 0-B/op-Vertrag ausnimmt. Gemessen wird deshalb der Anteil von
gift selbst; er muss 0 sein. Die Gesamtzahl inklusive View-Konstruktion wird
danebengestellt und beobachtet, aber nicht als Schwelle gefuehrt.

example-gallery und example-effects erhalten reproduzierbare Szenarien und
maschinell lesbare Messausgaben. Erfasst werden Build-/Layout-Aufrufe, sichtbare
Nodes, Uploadbytes, Queuealter, Cache-Hits, Platzhalterdauer, Allokationen, Heap,
RSS soweit verfuegbar und geschaetzter GPU-Bildspeicher. CPU-Zeiten,
Draw-/Swap-Intervalle und echte GPU-/Praesentationszeiten werden nicht vermischt.

Auf der Zielhardware getrennt pruefen:

| Szenario | Aussage |
| --- | --- |
| 10k / 100k Platzhalter | Kosten des Index und der Virtualisierung |
| Warme reale Bilder | Rendering, Batching und Cache-Stabilitaet |
| Kalter Thumbnail-/Datei-/HTTP-Cache | Decode, I/O, Upload-Stalls, GC und Nachladezeit |
| Schnelle Spruenge und Richtungswechsel | Priorisierung, Abbruch und Recycling |
| Resize und Layoutwechsel | Reflow, Scrollanker und alte Layoutresultate |
| Border / Shadow / Reduced Glass / Full Glass | Isolierte Effektkosten |
| Langes Scrollen, Minimieren, Wiederherstellen | Speicherplateau und Lifecycle |

Mesa, Display-Stack, RAM, Datentraeger, Aufloesung, Skalierung und
Temperatur/Throttling protokollieren. Eine Budgetverletzung muss sichtbar sein;
keine stillschweigende Verringerung der Bildanzahl oder Effektqualitaet im
Benchmark.

## 14. Bewusst nicht im MVP

Damit der Umfang nicht unbemerkt waechst, ausdruecklich ausgeschlossen:

Bidi/RTL, vertikale Schrift, Font-Fallback-Ketten, IME im Sinne der
CJK-Komposition, Subpixel-Positioning, Multiwindow, native
Accessibility-Bridges, Pinch-Zoom und Rotation, RAW- und Videoformate,
Fraktionale DPI-Skalierung, Internationalisierung der Beispiele,
On-Demand-Rendering, eigene Atlas-Engine, Signal-/Effect-Graph.

Fehler-/Logging-Strategie und API-Stabilitaet sind in Abschnitt 15 geregelt.

### Aufgehobene Ausschluesse

Der erste Aufschlag ist abgeschlossen. Der Auftraggeber hat danach fuenf
Punkte angefordert, die hier ausgeschlossen waren. Diese Liste beginnt mit
dem Satz, dass der Umfang nicht unbemerkt wachsen soll; also wird das
Wachstum hier bemerkt und begruendet, statt im Code zu passieren.

- `Texteditor` faellt. Begruendung: Abschnitt 19. Was bleibt, ist `IME` im
  engeren Sinn, also Kandidatenfenster und Komposition fuer CJK. Umlaute,
  AltGr und Dead Keys sind kein IME, sondern die normale Uebersetzung von
  Tastendruecken in Zeichen, die jede Tastatur ausserhalb der USA braucht.
  Der bisherige Text hat beides in einen Topf geworfen; das war falsch.
- `Theming/Dark-Mode-System` faellt, aber nur zur Haelfte: Abschnitt 20
  fuehrt semantische Farben und einen Hell-/Dunkel-Umschalter ein. Ein
  `System` im Sinne vererbter Umgebungswerte entsteht ausdruecklich nicht,
  weil Abschnitt 4 ab Zeile 189 dagegen argumentiert und dieses Argument
  weiter gilt.
- `Fraktionale DPI-Skalierung` bleibt ausgeschlossen und wird praezisiert.
  (Nachtrag 05.12.2026: fuer eine *gewaehlte* Dichte in Viertelschritten
  aufgehoben, siehe Abschnitt 54; was eine Plattform meldet, wird weiter
  ganzzahlig gerundet.)
  Ausgeschlossen war nie die Geraetedichte als solche, sondern der
  gebrochene Faktor. Ganzzahlige Dichte war nirgends verboten und nirgends
  vorgesehen; sie war eine Luecke, die dieser Ausschluss zugedeckt hat.
  Abschnitt 18 schliesst sie.
- `Animationskurven jenseits einfacher Interpolation` faellt. Das
  Liquid-Glass-Beispiel braucht sie, und Abschnitt 8 hat die Kostenseite von
  Glass bereits vermessen.
- `Font-Fallback-Ketten` bleibt ausgeschlossen. Abschnitt 17 bringt ein
  Font-Register, das ist nicht dasselbe: das Register waehlt eine Schrift
  anhand von Familie, Gewicht und Stil, es setzt keine zweite Schrift fuer
  fehlende Glyphen ein.
- `Pinch-Zoom und Rotation` faellt. Fuer den Bildbetrachter des
  Folgeprojekts ist ein zoombares Bild mit Vollbildansicht angefordert;
  Abschnitt 26 haelt Recherche, Entscheidungen und Messungen fest.
- `Videoformate` faellt, `RAW` bleibt ausgeschlossen. Fuer ein Folgeprojekt
  ist ein integrierter Videoplayer mit Ton angefordert. Abschnitt 25 haelt
  Machbarkeit, Messungen und Architektur fest; `render.OpVideo`,
  `render.Videos`, `render.AudioOutput`, das Paket `video` und
  `ui/videoplayer` setzen sie um.

- `IME im Sinne der CJK-Komposition` bleibt ausgeschlossen, auch nach
  Abschnitt 52. Dort kommt eine Naht zur Systemtastatur von Android und iOS
  hinzu (`TextInputClient`, `EventTextReplace`, `App.ReplaceText`), aber
  ohne Preedit, Unterstreichung und Kandidatenfenster: das Wort, das die
  Systemtastatur noch zusammensetzt, steht als gewoehnlicher Text im Feld
  und wird bei jeder Aenderung ersetzt. Das ist Wachstum, und es ist hier
  vermerkt; die Komposition selbst bleibt der Plattform.

Nicht aufgehoben, sondern nie enthalten: Zwischenablage und
Bildschirmtastatur kommen in diesem Dokument bis hier nicht vor. Sie sind
in Abschnitt 19 geregelt.

## 15. API-Stabilitaet, Fehler und Logging

### API-Stabilitaet

Die API ist **vorerst nicht stabil**. Es gibt keine Deprecation-Frist, keine
Migrationshilfen und keine Zusage zu Signatur-, Namens- oder
Verhaltenskonstanz. Breaking Changes duerfen jederzeit und ohne Ankuendigung
erfolgen, auch innerhalb eines Schrittes.

Das Modul bleibt auf v0. Es wird kein `/v2`-Pfad und kein Stabilitaetsversprechen
in der Dokumentation behauptet.

Der Uebergang zu stabiler API erfolgt **ausschliesslich auf ausdrueckliche
Ansage des Projekteigners**, nicht automatisch nach Abschluss von Schritt 5 und
nicht abgeleitet aus dem Reifegrad. Bis dahin ist "das hat sich geaendert" kein
Fehlerbericht. Ab dieser Ansage wird dieser Abschnitt durch eine konkrete
Kompatibilitaetspolitik ersetzt.

### Fehlerbehandlung

- Programmierfehler im Vertrag von Gift werden mit Panic und klarer Diagnose
  abgewiesen, nicht stillschweigend toleriert: Typwechsel unter gleichem
  State-Key, Verletzung des Slice-Ownership, State-Zugriff ausserhalb des
  UI-Executors, Build waehrend `Draw`.
- Nicht jede dieser Pruefungen ist im Release-Build aktiv. Typwechsel, Build
  waehrend `Draw` und Re-Entranz panicken immer. Slice-Ownership,
  Duplikat-Keys und die UI-Executor-Pruefung sind nur unter dem Build-Tag
  `giftdebug` aktiv, weil ihre Erkennung sonst den 0-B/op-Vertrag aus
  Abschnitt 11 im Eventhandler-Pfad verletzen wuerde. Fuer nebenlaeufige
  Fehler ist ohnehin `-race` das verbindliche Werkzeug, nicht diese
  Laufzeitpruefung.
- Laufzeitfehler aus der Aussenwelt sind normale Werte: I/O, HTTP, Decode,
  Cache. Sie werden ueber den asset-Vertrag zurueckgegeben und fuehren zu einem
  sichtbaren Fehlerzustand der betroffenen Kachel, nie zum Abbruch des Frames.
- Ein Fehler erzeugt keinen Retry-Sturm. Fehlgeschlagene Quellen bekommen einen
  Backoff und werden bis zur Revisionsaenderung nicht erneut geladen.
- **Vorlaeufig gegenueber dauerhaft ist ein Typ, kein Kommentar.** Nachtrag aus
  Review-Gate 5. Die Pipeline unterscheidet sorgfaeltig zwischen Fehlern, die
  ein erneuter Versuch behebt (Saettigung, Backoff), und solchen, die er nicht
  behebt (kein Bild, zu gross, kaputte URL) - und reichte dem Konsumenten dann
  ein blankes `error` in einem Feld. **Beide** Konsumenten haben daraufhin eine
  voruebergehende Ablehnung dauerhaft gemerkt: ein schneller Scroll vergiftete
  die Queue, die Queue lehnte ab, und die Kachel blieb fuer immer leer.

  Konsequenz: `Result` hat kein Feld mehr, das "ein Fehler" bedeutet. Es hat
  `Retry` und `Failure`, und beide Namen sagen, was zu tun ist. `Err` ist eine
  Methode, sodass `if res.Err != nil` nicht mehr durch `go vet` kommt. Die
  Regel dahinter gilt ueber diesen Fall hinaus: **wo zwei Pakete sich ueber die
  Bedeutung eines Fehlers einig sein muessen, gehoert die Unterscheidung in den
  Typ und nicht in die Dokumentation.** Ein dritter Konsument soll den Fehler
  nicht wiederholen koennen, nicht bloss davor gewarnt werden.

  Nachtrag dazu: nicht jeder Backoff ist voruebergehend. Eine unter Quarantaene
  stehende Quelle liefert Backoff und kommt ohne Revisionsaenderung nie wieder
  frei. Waere die als wiederholbar eingestuft worden, haette ein 404 in einem
  stehenden Fenster eine abgelehnte Anfrage und ein Relayout **je Frame,
  dauerhaft** erzeugt - eine leere Kachel gegen eine Endlosschleife getauscht.
  Deshalb ist Quarantaene ein eigener, endgueltiger Fehler.
- Gift ruft in keinem Pfad `os.Exit` oder `log.Fatal`.

### Logging

Regel: **Logging darf die Performance nicht beeinflussen.** Daraus folgt eine
harte Trennung.

**Frame-Hotpath: kein Logging.** In `Update` und `Draw` wird nicht geloggt, auch
nicht auf Debug-Level und auch nicht hinter einer Levelpruefung. Der Grund ist
nicht nur die Ausgabe, sondern die Konstruktion der Attribute: jedes
`slog.Any`/`slog.String` im Hotpath erzeugt Allokationen und verletzt den
0-B/op-Vertrag aus Abschnitt 11. Eine Verletzung faellt im Allokationsbenchmark
des Go/No-Go auf.

**Stattdessen: Zaehler.** Der Frame-Pfad schreibt ausschliesslich in eine
vorallozierte Diagnostik-Struktur mit einfachen numerischen Feldern, ohne
Formatierung, ohne Interface-Boxing, ohne Locks im Normalfall. Sichtbare Nodes,
Uploadbytes, Cache-Hits, verpasste Intervalle und die effektive Glass-Stufe sind
Zaehler, keine Logzeilen.

Die Zaehler werden ausserhalb des Hotpaths abgegriffen: entweder durch die
Anwendung per Snapshot-Methode oder durch einen optionalen Diagnose-Sink mit
niedriger Rate, hoechstens einmal pro Sekunde. Nur dort entsteht ein
`slog.Record`. Die maschinenlesbaren Messausgaben aus Abschnitt 13 speisen sich
aus diesem Snapshot, nicht aus Logparsing.

**Ausserhalb des Hotpaths: `log/slog`.** Lifecycle, Asset-Pipeline, Cache,
Backend-Initialisierung und Fehlerpfade verwenden slog. Fuer Domain- und
Anwendungscode ist slog verbindlich; Gift gibt keine eigene Logger-Abstraktion
und kein eigenes Logger-Interface vor.

- Gift loggt nie nach `slog.Default()`. Der Logger wird bei der App-Konstruktion
  uebergeben; ohne Angabe ist Logging aus, nicht "Default".
- `context.Context` wird in der asset-Pipeline durchgereicht, damit die
  Anwendung ihren Handler mit Requestbezug anreichern kann.
- Kosten entstehen nur bei aktivem Level: teure Attribute werden hinter
  `Logger.Enabled` oder `slog.LogValuer` gebildet, nie unbedingt.
- Keine Zugangsdaten, Tokens oder vollstaendigen authentifizierten URLs in
  Logs oder Cache-Dateinamen, siehe Abschnitt 9.
- Levelgebrauch: `Error` nur fuer Fehler, die der Anwender sehen muss;
  `Warn` fuer degradierte Qualitaet, etwa Rueckfall auf Glass Reduced;
  `Info` fuer Lifecycle und Konfiguration; `Debug` fuer Pipeline-Details.
  Kein `Info` pro geladenem Bild bei 100.000 Eintraegen.

Getestet wird: ein Allokationsbenchmark des Frame-Pfads mit aktivem
Debug-Level-Logger muss weiterhin 0 B/op liefern.

## 16. Im Review zu bestaetigen

1. Modulpfad `github.com/worldiety/gift`, Go 1.27, Ebitengine 2.10.1.
2. Frame-Modell: Vollredraw jedes Frames, Invalidierung spart CPU-Arbeit und
   nicht Fuellrate, kein On-Demand-Rendering.
3. Package-Grenzen: kleine Modulwurzel fuer Runtime-Vertraege, ein ui-Package,
   eigenstaendiges asset und render, genau ein konkretes Backend.
4. Style-Semantik: feste Zeichenreihenfolge statt positionsabhaengiger SwiftUI-
   Modifier-Wrapper im ersten Aufschlag. Slice-Ownership geht an Gift ueber.
5. Effekte: Border/Shadow regulaer, Glass Reduced als Default-Einzelpass,
   Glass Full experimentell mit Regionskopie und Kawase-Kette, Adaptive
   messungsbasiert. Keine Apple-Pixelparitaet, keine Full-Glass-60-fps-Zusage.
6. Text: go-text/typesetting, LTR ohne Bidi und ohne Font-Fallback im MVP.
7. Eingabe: Maus, Tastatur und einfache Touch-Gesten inklusive kinetischem
   Scrollen gehoeren in den ersten Aufschlag.
8. Galerie: Masonry und Justified/Brick, automatische lokale/HTTP-Bildpipeline,
   Platzhalter als bewusstes Verhalten bei fehlenden Bildern.
9. Abnahmeschwellen aus Abschnitt 13 und das Go/No-Go nach Schritt 1.
10. Plattformumfang und Ausschlussliste aus Abschnitt 14.
11. API vorerst instabil, Stabilisierung nur auf ausdrueckliche Ansage.
    Kein Logging im Frame-Hotpath, Zaehler statt Logzeilen, `log/slog`
    ausserhalb des Hotpaths und verbindlich im Domain-Code.

## 17. Fonts und Font-Register

Die Beispiele suchen heute jeweils mit einer eigenen, dreimal kopierten
`loadFont` vier Systempfade ab und fallen auf einen CWD-relativen Pfad
zurueck. Das ist aus drei Gruenden zu ersetzen, und nur der erste ist
offensichtlich:

1. Auf einem minimalen Pi-OS-Image greift kein einziger Pfad.
2. Die *gewaehlte* Schrift unterscheidet sich je Plattform, also ist jedes
   Pixelergebnis der Beispiele konstruktionsbedingt maschinenabhaengig.
3. `gifttest` kann Anwendern keine stabilen Goldens anbieten. Die Testschrift
   liegt unter `internal/` und wird ueber einen relativen Pfad geladen; beides
   ist ausserhalb dieses Moduls nicht erreichbar.

### Register statt Einzelslot

`ui.SetDefaultFont` setzt eine einzige globale Variable. Zwei
Side-Effect-Importe wuerden einander in nicht festgelegter
`init`-Reihenfolge lautlos ueberschreiben. Deshalb ein Register, das eine
Schrift unter Familie, Gewicht und Stil aufnimmt, mit `gift.RegisterType` als
Vorbild fuer die Registrierung zur Paketinitialisierung.

Das Register loest *aus den registrierten Schriften* auf. Es ist keine
Fallback-Kette: fehlt ein Glyph in der gewaehlten Schrift, wird keine zweite
Schrift befragt. Abschnitt 14 haelt diesen Ausschluss aufrecht.

### Mitgelieferte Schriften

Zwei optionale Pakete, die nichts kosten, solange sie nicht importiert
werden. Das ist dasselbe Argument, das `internal/stress` fuer seine
eingebettete Schrift bereits fuehrt.

- Inter, statische Instanzen aus dem Upstream-Release v4.1.
- IBM Plex Mono.

Belegte Einschraenkung, die die Quelle der Schriften bestimmt:
`go-text/typesetting` v0.3.5 erkennt in `font/opentype/reader.go` die
Signatur `wOFF`, aber nicht `wOF2`. Die Schriften im untersuchten
Nago-Stand liegen fuer Inter ausschliesslich als WOFF2 vor (Magic
`774f4632`); IBM Plex Mono liegt dort zusaetzlich als WOFF1 vor. Inter wird
deshalb nicht aus dieser Quelle uebernommen, sondern als TTF vom Upstream
bezogen. Ein WOFF2-Decoder in Go waere Brotli plus die
glyf-Ruecktransformation und steht in keinem Verhaeltnis zum Nutzen.

`gifttest.Options` erhaelt ein Font-Feld, damit ein Golden nicht mehr davon
abhaengt, was irgendein anderer Test zuletzt global gesetzt hat.

## 18. Geraetedichte

Die Zielplattform ist ein Pi bei 1920x1080, also Dichte 1. Auf einer
Entwicklungsmaschine mit Retina-Display ist die Ausgabe sichtbar unscharf.
Die Ursache ist nicht kosmetisch:

`backend/ebiten/run.go` implementiert `Layout(int, int) (int, int)` und gibt
die Groesse unveraendert zurueck. Ebitengine rendert damit in ein Bild in
logischer Groesse und skaliert es gefiltert auf den physischen Framebuffer.
`DeviceScaleFactor` wird nirgends aufgerufen. Glyphen rastern bei
Punktgroesse, und der Renderer dokumentiert die Annahme, der Massstab sei
eins, mit `FilterNearest` fuer Glyphen.

Verbindlich:

- `LayoutF` statt `Layout`, Dichte aus `ebiten.Monitor().DeviceScaleFactor()`
  beim Start und bei Monitorwechsel.
- Ein Dichte-Transform an der Wurzel der Display-Liste. Die Shaderseite ist
  darauf vorbereitet: `deviceScale` backt Radius, Strichbreite, AA-Rand,
  Schattensigma und Refraktion bereits aus dem Transform.
- Glyphen rastern in Geraetepixeln. Der Atlas-Key traegt bereits eine
  Groesse; er traegt sie dann in Geraetepixeln.
- Die Bildleiter waehlt ihre Sprosse in Geraetepixeln. Heute waehlt sie nach
  der Layoutgroesse in Punkten, ein Foto ist also auf einem 2x-Display
  unabhaengig vom Framebuffer-Problem um den Faktor zwei unterversorgt.

Ganzzahlige Faktoren sind zugesagt. Gebrochene Faktoren bleiben nach
Abschnitt 14 ausgeschlossen; trifft gift einen solchen, rundet es und
dokumentiert das Ergebnis, statt Genauigkeit zu behaupten, die es nicht hat.

Ein Steuerelement, das nur aus Rechtecken mit Radius besteht, rechnet selbst
**nicht** mit der Dichte. Die Skalierung steht in genau einem Transform an der
Wurzel der Display-Liste, und der Shader backt Radius, Strichbreite und
AA-Rand daraus. Ein Widget, das zusaetzlich runden wuerde, rundet zweimal.
Die Dichte betrifft nur, was gerastert wird: Glyphen, Icons und die
Bildleiter. Auch Layout und Zeigereingabe bleiben durchgehend logisch — eine
Trefferflaeche von 44 Pixeln ist bei jeder Dichte dieselbe Flaeche.

## 19. Texteingabe, Zwischenablage und Bildschirmtastatur

### Der Rune-Kanal ist die Voraussetzung

`backend/ebiten/input.go` fragt dreizehn fest verdrahtete physische
Tastencodes mit `IsKeyPressed` ab. Ebitengines eigene Dokumentation haelt zu
dieser Funktion fest, dass ein `Key` eine physische Taste des US-Layouts
bezeichnet, und stellt `AppendInputChars` als die
lokalisierungsabhaengige Uebersetzung nach Unicode daneben. gift ruft
`AppendInputChars` nirgends auf.

Die Folge ist nicht, dass Umlaute kaputt sind. Die Folge ist, dass **kein
druckbares Zeichen das Framework erreicht**. Ein perfektes `ui.TextField`
bekaeme null Zeichen. Der Rune-Kanal ist daher der erste Schritt und die
Voraussetzung fuer alles Weitere in diesem Abschnitt.

Dazu: `gift.Key` wird um Backspace, Delete und die fuer Kurzbefehle noetigen
Buchstaben erweitert. Tastenwiederholung baut gift selbst, weil Ebitengine
keine hat; das steht seit dem ersten Aufschlag in diesem Dokument, bisher
mit dem Zusatz, ein Texteditor braeuchte sie und sei ausgeschlossen. Der
Zusatz entfaellt, die Aussage bleibt.

### Zwischenablage ohne cgo

Ebitengine 2.10.1 hat keine oeffentliche Zwischenablage-API. Die
GLFW-Implementierung liegt unter `internal/` und ist nach den Importregeln
von Go dauerhaft unerreichbar. Eine externe Abhaengigkeit ist also
unvermeidlich; sie darf aber den cgo-freien Kern nicht brechen, weil
`CGO_ENABLED=0 GOOS=linux GOARCH=arm64` zur Abnahmematrix gehoert.

Deshalb purego, als optionales Paket per Side-Effect-Import. `purego` ist
bereits indirekte Abhaengigkeit ueber Ebitengine. purego fuehrt Linux auf
amd64 und arm64 als Tier 1 und bringt fuer `!cgo` einen eigenen
dlopen-Pfad mit; auf Darwin liegt ein vollstaendiger ObjC-Runtime bei.

- macOS: `NSPasteboard` ueber den ObjC-Runtime. Kein Eventloop, aber ein
  eigener OS-Thread-Zwang aus einem anderen Grund: `NSAutoreleasePool` ist
  thread-gebunden. `init` legt den Pool auf den Pool-Stack des **aufrufenden**
  Threads, `drain` nimmt ihn von demselben Stack. Eine Goroutine ist kein
  Thread und darf an jedem Preemption-Punkt wandern — und die purego-Aufrufe
  dazwischen sind solche Punkte. Ohne `runtime.LockOSThread` ist das ein
  seltener Speicherzugriffsfehler in libobjc mit `drain` als Program Counter.
  Beide Plattformhaelften sperren den Thread also, aus verschiedenen Gruenden:
  X11 wegen des blockierenden `XNextEvent`, macOS wegen dieser Bindung. Der
  Fehler trat vor der Behebung in etwa drei Prozent der Laeufe von
  `go test ./clipboard/ -count=3` auf und sah dadurch lange wie ein Gespenst
  aus; der Regressionstest erzwingt die Wanderung und macht daraus einen
  sicheren Fehlschlag.
- Linux/X11: `libX11.so.6` per dlopen, mit einer **eigenen**
  Display-Verbindung und einem unsichtbaren Fenster auf einem eigenen
  OS-Thread. Das ist keine Umstaendlichkeit, sondern X11: wer kopiert, wird
  Owner der `CLIPBOARD`-Selection und muss `SelectionRequest` bedienen,
  solange der Inhalt gelten soll. Ebitengines Verbindung ist dafuer nicht
  erreichbar.
- Windows: Best-Effort. Der Plattformumfang nach Abschnitt 1 kennt Windows
  nicht als Ziel.

Zwei Dinge werden nicht zugesagt: das INCR-Protokoll fuer grosse Transfers
entfaellt zunaechst, die uebertragbare Groesse wird gedeckelt und
dokumentiert. Und der Inhalt verschwindet unter X11 mit dem Prozessende;
das ist Standardverhalten und kein Fehler.

### Bildschirmtastatur

Auf dem Desktop und dem Kioskziel bietet Ebitengine weder IME noch eine
Moeglichkeit, eine native Bildschirmtastatur zu oeffnen, und auf dem
Kioskziel existiert ohnehin keine. (Auf Android und iOS oeffnet
`exp/textinput` die Systemtastatur; siehe Abschnitt 52 und den Nachtrag
unten.) gift zeichnet sie also selbst, als Overlay im vorhandenen `ZStack`,
eingeblendet auf `EventFocusGained`. Fuer das Freihalten des Eingabefelds
dient das bereits vorhandene und getestete `ScrollIntoView`.

Zwei Praezisierungen, nach der Umsetzung nachgetragen. Beide standen hier zu
knapp, und beide wurden beim Bauen gefunden, nicht beim Planen:

`ScrollIntoView` allein genuegt nicht, und zwar aus einem Grund der
Reihenfolge, nicht des Koennens. Wenn das Feld um Freistellung bittet, ist es
in der Eingabephase; die Tastatur wird erst danach im selben Frame gebaut und
vermessen. Die erste Freistellung hat also nichts, wovor sie ausweichen
koennte. Es braucht daher eine Kennzeichnung des verdeckenden Knotens und
eine nachgezogene zweite Freistellung. Das ist Verkabelung, damit der hier
genannte Mechanismus zum richtigen Zeitpunkt laeuft, und kein zweiter
Mechanismus.

Das Overlay kann ein Feld nicht freistellen, das die **letzte** Zeile eines
Formulars ist. Ein Container kann nur so weit heben, wie er noch scrollen
kann, und unterhalb der letzten Zeile ist kein Inhalt mehr. Ein
Content-Inset, der den Scrollbereich waehrend der Einblendung verlaengert,
waere die Loesung von iOS und Android; er greift aber in `ScrollInfo`, die
Proportionen des Scrollbalkens, die Overscroll-Verkettung und die
Fling-Begrenzung ein und ist damit nicht klein. Er bleibt vorerst
ausgeschlossen. Stattdessen gilt: das Overlay ist die richtige Anordnung,
wenn hinter der Tastatur kein Scrollcontainer liegt; liegt dort einer, ist
die Spaltenanordnung exakt, weil der Viewport dann wirklich schrumpft. Beide
Wege sind dokumentiert und getestet, und die Hoehe der Tastatur ist abfragbar,
damit eine Anwendung sich stattdessen Platz lassen kann.

Nachtrag, gefunden von einer Anwendung (Fotobox, 800x480, ohne
Hardwaretastatur): Die Ueberdeckung war der falsche Standard. Die Tastatur
nimmt dort mehr als die Haelfte des Fensters ein und verdeckte genau die
Bedienelemente am unteren Rand, die man beim Tippen braucht; jede Scrollansicht
brauchte einen Platzhalter in Tastaturhoehe. Ein `ZStack` (und damit
`ui.Window`), der ein `ui.OnScreenKeyboard()` als direktes Kind hat, legt
seine uebrigen Kinder deshalb jetzt standardmaessig im Bereich neben der
Tastatur aus, solange sie sichtbar ist ("adjustResize" von Android). Das ist
kein Content-Inset: der Viewport schrumpft wirklich, wie in der
Spaltenanordnung, und die zweite Freistellung ist dann exakt. Entschieden wird
im Layout anhand der gemessenen Tastaturhoehe; eine verborgene Tastatur misst
null und aendert kein Pixel. Die Fensterflaeche von `ui.Window` bleibt voll
gross. `Overlay.AvoidKeyboard(false)` stellt die Ueberdeckung wieder her; fuer
diesen Fall und fuer eine verpackte Tastatur bleibt die Verdeckungsmarkierung
mit ihrer oben beschriebenen Grenze bestehen. Ein `ui.Modal` gehoert in das
Fenster neben die Tastatur, dann liegt auch das Sheet oberhalb der Tastatur.

**Die Einblendung haengt an einem ausdruecklichen Kioskschalter, nicht an
`PointerKind`.** Begruendung, und sie ist belegt: Ebitengines Dokumentation
zu `AppendTouchIDs` haelt fest, dass die Funktion auf Desktops nichts tut;
dieser Umstand steht bereits in `backend/ebiten/input.go` und in
Abschnitt 7. Auf Raspberry Pi OS mit X11 meldet sich ein Touchscreen als
Maus. Eine an `PointerTouch` gebundene Einblendung wuerde auf genau der
Hardware nie ausloesen, fuer die sie gebaut wird.

Nachtrag (26.11.2026, Abschnitt 52): Auf Android und iOS bedient die
Systemtastatur die Anforderung. Ein Feld fragt dort ohne den Kioskschalter
nach einer Tastatur, weil das Backend mit
`App.SetPlatformKeyboardAvailable` meldet, dass die Plattform eine hat; das
ist dieselbe ausdrueckliche Aussage ueber das Geraet, nur vom Backend
statt von `main`, und wieder nicht `PointerKind`. Solange die
Systemtastatur oben ist (`App.SetPlatformKeyboardActive`), bleibt die
gezeichnete unten und meldet keine Verdeckung; den Platz schafft die
Plattform. Felder, die die Systemtastatur nicht bedienen kann (`DateField`,
`TimeField`, kein `TextInputClient`), bekommen weiter die gezeichnete, wenn
die Anwendung sie platziert hat. Ohne Meldung und ohne Schalter fragt kein
Feld; das ist jeder Desktop, unveraendert.

Nachtrag (04.12.2026): Sprachen. Ein Kiosk wird von einem Besucher nach dem
anderen benutzt; jeder waehlt womoeglich zu Beginn eine Sprache, und ein Name
braucht manchmal Buchstaben einer dritten. Die Tastatur hat deshalb Layouts
fuer Deutsch, Englisch, Franzoesisch, Spanisch, Polnisch, Rumaenisch und
Russisch, eine Sprachtaste mit Globus, die eine Seite mit den Layouts oeffnet,
und Akzente auf langen Druck (`EventLongPress`), die innerhalb der Tastatur
ueber den Tasten darueber gezeichnet werden. Welches Layout ein Feld bekommt,
sind drei Antworten, die spezifischste gewinnt: der Standard des Geraets
(`ui.SetKeyboardLanguages`, sonst Deutsch; der Kiosk setzt ihn aus seiner
Sprache), der Hinweis des Besuchs (`ui.SetKeyboardHint`, von der Anwendung bei
der Sprachwahl gesetzt) und die Wahl des Nutzers mit der Sprachtaste. Die
Anwendung besitzt Standard und Hinweis und entscheidet, wann ein Besuch endet
(`ui.ResetKeyboard`), weil nur sie das weiss. Die Tastatur besitzt die Wahl und
deren Lebensdauer, weil ausserhalb niemand sie sieht: mit Hinweis endet sie,
wenn die Tastatur zuklappt, ohne Hinweis bleibt sie bis zum Zuruecksetzen,
einem neuen Hinweis oder `IdleReset`. Ein Hinweis darf das Zuruecksetzen nach
Leerlauf nicht selbst ausloesen: er spiegelt die Sprache der Anwendung, und
ihn unter ihr zu loeschen hinterliesse eine franzoesische Oberflaeche mit
deutscher Tastatur. Layouts werden als Funktion registriert
(`ui.RegisterKeyboardLayout`) und erst gebaut, wenn sie angezeigt werden; im
Speicher liegt nur das angezeigte, die Sprachseite nur, solange sie offen ist.
Eine Taste mit Akzenten tippt beim Loslassen statt beim Druecken, damit ein
langer Druck sie noch anbieten kann.

## 20. Semantische Farben

Es gibt heute keine benannte Farbe. Jede Farbe ist ein Literal an der
Aufrufstelle, und jede Anwendung erklaert ihre Palette als Paketvariablen.

Eingefuehrt werden benannte Farben, die aus einem prozessweiten Thema
aufloesen, und ein Umschalter zwischen hell und dunkel zur Laufzeit.

Ausdruecklich **nicht** eingefuehrt wird ein Umgebungsmechanismus, der Werte
den Baum hinunterreicht. Abschnitt 4 ab Zeile 189 haelt fest, dass Styling
eine Eigenschaft der konkreten Konstruktionsstelle ist und nicht etwas, das
man auf eine beliebige View anwenden kann. Dieses Argument gilt
unveraendert. Ein Themenwechsel loest einen Neuaufbau ueber `App.Invalidate`
aus.

Eine Nebenwirkung, die mitgebaut werden muss: `ButtonStyle` kennt kein
"dieses Feld wurde nicht gesetzt", und Abschnitt 8 nennt genau das als Grund,
warum Zustandsstile ganze Boxstile ersetzen statt feldweise zu mischen. Ein
Thema laesst sich unter einen teilweise gesetzten Stil nur legen, wenn es
diese Unterscheidung gibt. Das Muster dafuer existiert bereits als
`hasFG` beim Textvordergrund.

## 21. Icons

Icons werden auf der CPU gerastert und als Bild gezeichnet. Es entsteht
**kein** Pfad-Primitiv in der Display-Liste. Begruendung, belegt:

- Der eine Shader ist ein Rounded-Box-SDF, und alle vier
  Vertex-Custom-Attribute sind belegt. Die Datei haelt selbst fest, dass ein
  fuenfter Wert bereits im Shader neu berechnet werden musste, weil kein
  Slot mehr frei war. Uniforms scheiden aus, weil sie in Ebitengine eine
  `map[string]any` sind und pro Operation allozieren wuerden.
- Ein zweiter Shader ist ein zweites Material und damit ein zusaetzlicher
  Draw-Call, also genau das, was der Ein-Shader-Entwurf vermeidet.
- Ein `OpPath` braeuchte eine Seitentabelle nach dem Vorbild der Glyphen und
  acht weitere Bytes im `Op`. Das waere die dritte Vergroesserung.

Der CPU-Weg kostet dagegen nichts Neues: `golang.org/x/image/vector` ist
bereits direkte Abhaengigkeit und wird in `internal/text` genau dafuer
verwendet. Eine Deckungsmaske mit Farbe erst zur Zeichenzeit ist dort
bereits das tragende Prinzip, und `OpImage.Color` ist ein Multiply-Tint,
also faerbt eine weisse Maske mal Vordergrundfarbe korrekt und
kantengeglaettet.

Die SVGs werden zur Bauzeit per `go:generate` zu Pfadsegmenten vorgeparst
und eingebettet. Damit entsteht kein SVG-Parser im Frame-Pfad und keine
neue Abhaengigkeit. Gerastert wird pro Groesse und zwischengespeichert; der
Frame-Pfad bleibt bei 0 B/op nach Abschnitt 11.

Der vorhandene Glyph-Atlas wird **nicht** wiederverwendet. Dieser Absatz hat
frueher das Gegenteil verlangt; die Umsetzung hat gezeigt, dass die Forderung
nicht erfuellbar ist, ohne dem heissesten Cache des Renderers einen Zweig
hinzuzufuegen. Der Atlas ist kein Deckungscache mit glyphfoermigem
Schluessel, sondern ein Glyphcache: sein Schluessel ist
`{FontID, Groesse, GlyphID}`, und sein Miss-Pfad schlaegt eine `*text.Font`
nach und rastert einen Umriss aus deren Tabellen. Ein Icon hat weder Font
noch Glyph-ID noch Umriss; es koennte den Atlas nur als Glyph einer Schrift
passieren, die es nicht gibt. Auch die Regalpackung ruht auf einer Annahme,
die Text erfuellt und Icons nicht: dass alle Glyphen einer Schrift in einer
Groesse aehnlich hoch sind.

Icons gehen deshalb durch `render.Images`, das genau diese Form von Problem
schon bedient: Residenz, ein Uploadbudget pro gezeichnetem Frame, Verdraengung
nach Alter und Bytes, und eine Generation, die ein verfallenes Handle
erkennbar macht statt ein falsches Bild zu zeigen. Abschnitt 14 bleibt
gewahrt, weil keine zweite Atlas-Engine entsteht; dreissig Zeilen Map auf
einem vorhandenen Dienst sind keine.

Der Preis gehoert dazu: eine Textur je Icon und Groesse statt einer
gemeinsamen Seite, also N Bildoperationen fuer N verschiedene Icons, die
nicht gebatcht werden. Bei Dutzenden Icons ist das tragbar, bei Tausenden
Glyphen waere es das nicht. Und weil das Uploadbudget pro gezeichnetem Frame
gilt, erscheint ein Schirm mit mehr neuen Icons als dem Budget erst ueber
mehrere Frames vollstaendig. Gemessen: acht pro Frame, also drei Frames fuer
zwanzig Icons. Ein Icon, dessen Upload abgelehnt wurde, zeichnet nichts und
holt es im naechsten gezeichneten Frame nach — es blitzt kein Platzhalter,
was fuer ein 16-Pixel-Symbol der schlechtere Fehler waere.

### Was `x/image/vector` nicht kann

Zwei Dinge, die dieser Abschnitt zunaechst verschwiegen hat, weil sie erst
beim Vermessen des Korpus sichtbar wurden. Beide sind der Grund, warum das
Paket groesser ist, als dieser Abschnitt vermuten liess.

**Der Rasterer fuellt, er strichelt nicht.** Die Haelfte des Korpus besteht
aus Strichen. Die Strichumrisse entstehen daher selbst, als Vereinigung
konvexer Stempel: ein Viereck je Segment, eine Verbindung je innerem Punkt,
eine Kappe je freiem Ende, alle gleich orientiert, sodass die
Nonzero-Fuellung genau ihre Vereinigung ist und keine Boolesche Operation
noetig wird. Ein versetzter Umriss wuerde sich selbst schneiden, sobald der
Pfad enger als die halbe Strichbreite dreht. Die Folge, die dazugehoert: die
Stempel ueberlappen, ein Strich laesst sich also nicht mit einer
transparenten Farbe zeichnen. Das kostet nichts, weil die Maske Deckung ist
und das Alpha in der Tinte steckt. Gestrichelt wird zur **Laufzeit**, nicht
vorab, weil der Umriss einer Kurve nur gegen eine Toleranz abgeflacht werden
kann und diese Toleranz von der Geraetepixelgroesse abhaengt, die der
Generator nicht kennt und der Cache-Miss sehr wohl.

**Der Rasterer kennt nur Nonzero.** Ein nennenswerter Teil des Korpus
deklariert `fill-rule="evenodd"`. Wie viele davon wirklich eine andere
Flaeche malen, ist zu **messen** und nicht zu schaetzen; gemessen waren es
45 von 211. Behoben wird das **offline**, indem Konturen nach Schachtelungs-
tiefe orientiert werden, und der Generator prueft jede Umorientierung gegen
die urspruengliche Evenodd-Fuellung, bevor er sie ausgibt.

Daraus das allgemeine Prinzip, das ueber diesen Fall hinausgeht und hier
festgehalten wird: **der Generator darf Arbeit tun, die der Frame-Pfad nicht
tun koennte, und alles, was der Frame-Pfad wiederholt tun muesste, gehoert in
den Generator.**

### Der Korpus, und was der Parser von ihm annimmt

Die Annahmen gehoeren aufgeschrieben, damit sie nachpruefbar sind, wenn der
Korpus sich aendert. Gemessen am Flowbite-Satz: **521 Dateien, 282 outline
und 239 solid**. Nur `<path>` und ein `<rect>`; kein `<g>`, keine
Transformationen, keine Verlaeufe. Keine Quadratiken. Der elliptische Bogen
ist mit Abstand der haeufigste Befehl und wird offline zu Kubiken. `solid/`
ist gefuellt, `outline/` gestrichelt mit Breite 2 und runden Kappen und
Verbindungen — wobei Miter der SVG-Standard ist und einige Pfade gar keine
Verbindung nennen, ihn also stillschweigend fordern.

Drei Ausnahmen, die je eine Regel im Code sind und ohne diese Notiz
willkuerlich aussaehen: ein abgerundetes `<rect>`, ein Pfad, der zugleich
gefuellt und gestrichelt ist, und ein Icon, dessen zweite Fuellung ein
literales Weiss ist und als Aussparung behandelt wird, weil ein Gift-Icon von
Bauart monochrom ist.

Icons gehen nicht durch `asset.Pipeline`. Die ist fuer Fotos gebaut, mit
Groessenleiter, Plattenspeicher-Cache und asynchroner Aufloesung; ein Icon
ist eingebettet, winzig und sofort verfuegbar, und ein einzelnes
Platzhalterbild fuer ein 16-Pixel-Symbol waere ein sichtbarer Fehler.

## 22. Weitere Bildformate

Abschnitt 12, Schritt 4 erlaubt weitere Formate ausdruecklich, sofern sie
ueber klar registrierte Decoder laufen. HEIF/HEIC ist weder RAW noch Video
und faellt daher nicht unter den Ausschluss in Abschnitt 14.

Eine Luecke im vorhandenen Vertrag muss dafuer geschlossen werden:
`asset/decode.go` liest die Orientierung nur fuer JPEG und nur aus EXIF. Ein
registrierter Decoder kann seine eigene Orientierung heute nicht melden.
HEIC traegt sie in den Boxen `irot` und `imir`. Es braucht daher eine
optionale Schnittstelle, ueber die ein Decoder seine Orientierung angibt.
Der Cache-Key traegt die Orientierung bereits, eine korrekt gemeldete
Orientierung wird also von selbst richtig zwischengespeichert.

`mimeByExtension` kennt nur `.jpg` und `.png` und wird ergaenzt. Da
Sniffing ohnehin Vorrang vor dem Medientyp hat, ist das die zweite
Verteidigungslinie und nicht die erste.

### Skaliertes JPEG mit libjpeg-turbo

Kamerafotos haben 12 bis 50 Megapixel. `image/jpeg` dekodiert jedes Pixel,
und die Pipeline wirft fuer eine Galeriekachel fast alle wieder weg; auf dem
Raspberry Pi kostet das pro Bild einen grossen Teil einer Sekunde.
`asset/turbojpeg` laedt libjpeg-turbo (`libturbojpeg0` auf Raspberry Pi OS)
zur Laufzeit ueber purego, ohne cgo, und benutzt nur die TurboJPEG-2-API,
weil Bookworm libjpeg-turbo 2.1 ausliefert.

Der Vertrag bekommt dafuer die optionale Schnittstelle `asset.ScaledDecoder`:
Die Pipeline fragt nach mindestens der Kachelgroesse im gespeicherten Raster,
der Decoder waehlt den kleinsten Faktor aus 1/8, 1/4, 1/2 und 1/1, der das
noch erfuellt, und der Resampler erledigt den Rest. Die uebrigen Achtel
bietet die Bibliothek auch an, sie laufen aber ohne SIMD und waren gemessen
langsamer als ein voller Decode. Das Dekodierbudget (Abschnitt 9) wird vom
Decoder selbst beziffert, weiterhin aus dem Bild und dem Codec-Risiko: Ein
progressives JPEG haelt alle Koeffizienten in voller Groesse, gleich wie
klein die Ausgabe ist, ein Baseline-JPEG nur Ausgabe und Zeilenpuffer.

Die Anmeldung bleibt ausdruecklich (Abschnitt 12, Schritt 4). gift nimmt
libjpeg-turbo nicht von selbst, nur weil sie installiert ist: Die Pixel
beider Decoder sind nicht bitgleich, und Vorschaubilder, die sich mit den
installierten Paketen aendern, sind schwerer zu testen als eine Wahl der
Anwendung.

### Rechtlicher Hinweis zu HEIF/HEIC

Das Format ist unerwuenscht. Es ist mit diversen Patenten belastet, und die
unlizenzierte Nutzung kann durch einander widersprechende
Patentverwerterpools abgemahnt werden. Wir liefern deshalb **keine
Implementierung mit**, ermuntern niemanden zur Nutzung und raten im
Gegenteil davon ab. Wer die Unterstuetzung braucht, bindet sie selbst ein
und traegt die Verantwortung dafuer. Wir uebernehmen keine Haftung. Dies ist
keine Rechtsberatung.

## 23. Zweite Lieferung in pruefbaren Schritten

Wie Abschnitt 12: jeder Schritt endet in etwas Vorzeigbarem, und jeder
Schritt wird unabhaengig geprueft. Die sechs Review-Gates der ersten
Lieferung haben jeweils mindestens einen Blocker gefunden, den der
Implementierer nicht selbst gemeldet hatte. Das Verfahren bleibt.

### Schritt 6: Zwei Fehler im Scrollen

`pointer.dragged` wird nur beim Druck zurueckgesetzt, nicht beim Loslassen.
Touch entkommt dem, weil sein Slot beim Loslassen ganz genullt wird; die
Maus behaelt ihren Slot. Danach traegt jede Hover-Bewegung `Dragged`, der
Scroller haelt das fuer einen Zug, und der Rueckgabewert von
`StealPointer`, der genau das verhindern wuerde, wird verworfen.

Kein Test hat das gefunden, weil `Swipe` und `Fling` im Harness den
Touch-Pfad benutzen und kein Test die Maus **nach** dem Loslassen bewegt.
Der Regressionstest muss beides tun.

Dazu ein sichtbarer und greifbarer Scrollbalken fuer `ScrollView` und
`ImageGallery`. Die Geometrie liegt in `ScrollInfo` vollstaendig vor. Der
Griff muss `EventPointerMove` konsumieren, sonst nimmt ihm der Viewport
den Zug wieder ab.

Ergebnis: Galerie ohne klebendes Scrollen, mit Balken.

### Schritt 7: Fundamente

Abschnitt 18, Abschnitt 17, der Rune-Kanal aus Abschnitt 19 und
Abschnitt 20. Diese vier tragen alles Weitere und gehoeren deshalb vor die
Komponenten.

Ergebnis: scharfe Ausgabe auf 2x, eingebettete Schriften, stabile Goldens
fuer Anwender, ein Zeichen aus einer deutschen Tastatur kommt an, und ein
Beispiel schaltet zur Laufzeit zwischen hell und dunkel.

### Schritt 8: Eingabe und Icons

`ui.TextField` nach dem Muster von Button, Bildschirmtastatur, Icons.

Ergebnis: ein Eingabefeld mit Umlauten, Auswahl, Einfuegen und
Bildschirmtastatur im Kioskmodus.

### Schritt 9: Komponenten

Auswahl nach den Human Interface Guidelines: `ui.Toggle`, `ui.Slider`,
`ui.SegmentedControl` und `ui.ProgressBar`, jeweils nach dem Muster von
`ui.Button`. Navigation ueber eine TabBar, einen NavigationStack und eine
modale Ebene. Kitchen-Sink-Demo.

Ein inaktiver Tab und ein ueberdeckter Schirm bleiben **gemountet** und werden
nach Abschnitt 5 aus dem Bild genommen. Abmounten waere der Verlust von
Scrollposition und halb getippter Eingabe, was auf einem Kiosk der teuerste
Fehler ist. Gemountet **und gezeichnet** waere schlimmer, weil gift beim
Zeichnen nichts verwirft: eine unbestimmte Fortschrittsanzeige in einem
unsichtbaren Tab hielte das Geraet dauerhaft wach. Die modale Ebene ist die
ausdrueckliche Ausnahme — der Inhalt darunter wird weiter gezeichnet, sonst
waere der Abdunkler ein graues Rechteck.

Eingaben unter einer modalen Ebene faengt ein bildschirmfuellender Abdunkler,
die Tastatur eine Fokusfalle. Der Abdunkler allein genuegt nicht, weil
Tabulator keine Zeigerposition hat. `bildschirmfuellend` ist dabei das
tragende Wort und wird erzwungen: ein Navigationsbehaelter auf einer
unbegrenzten Achse wird abgewiesen, statt still zu schrumpfen. Ein Abdunkler
der Groesse null unter einem normal gezeichneten Dialog ist ein
Bestaetigungsdialog, der unbemerkt zur Dekoration wird, und das ist die
schlimmste Fehlerklasse dieses Projekts.

**Listenkomponenten.** `ui.List`, `ui.Row`, `ui.Card`, `ui.Divider` und
`ui.Badge`, dazu `cmd/example-kitchensink` als erster Schirm, der die ganze
zweite Lieferung gleichzeitig zeigt. `ui.List` **virtualisiert nicht**: jede
Zeile wird gebaut, gemessen und gezeichnet. Das ist eine Entscheidung und
keine fehlende Mechanik — `ui.Gallery` recycelt Kacheln und beweist, dass der
Mechanismus existiert —, und sie gilt nur unterhalb zweier gemessener
Grenzen, die in der Godoc der Komponente stehen muessen:

1. Ein Rebuild kostet linear etwa 2,8 µs je Zeile auf der Entwicklungs-
   maschine. Mit dem **angenommenen** Faktor zehn fuer den Pi 4 und einem
   halben Frame Budget sind das rund 280 Zeilen. Der Faktor ist eine Annahme
   und auf der Zielhardware nachzumessen.
2. Die Shaping-Grenze aus Abschnitt 11, in Zeilen ausgedrueckt rund 750.

Beide Zahlen gelten fuer den Ruhezustand ebenso wie fuer den Rebuild, und
beide werden derated angegeben oder gar nicht. Eine Kennzahl, die in einem
Dokument ohne Umrechnung steht, in dem alles andere umgerechnet ist, ist
schlimmer als keine — sie sieht um den Faktor zehn billiger aus, als sie ist.

**Die schmalste gepruefte Breite ist 360 logische Pixel**, bei den Dichten 1,
1,5 und 2. Eine Pruefung, die nur bis 480 reicht, prueft die Aussage nicht,
die das Beispiel ueber sich selbst macht.

Verbindlich fuer jedes dieser Steuerelemente:

- Die Trefferflaeche ist von der gezeichneten Groesse unabhaengig und misst
  mindestens 44 logische Pixel auf jeder Achse. Der Zielbildschirm ist ein
  Touchpanel; ein 31 Pixel hoher Schalter ist der richtige *Anblick* und ein
  schlechtes *Ziel*. Umgekehrt zeichnet ein Steuerelement nie ausserhalb seiner
  eigenen Grenzen: sichtbar, wo man nicht hinfassen kann, ist der gleiche
  Fehler andersherum.
- Ein ziehbarer Teil nimmt die Zeigererfassung und **konsumiert
  `EventPointerMove`**, sonst nimmt ihm ein umschliessender Viewport den Zug
  wieder ab — dieselbe Regel, die Schritt 6 fuer den Scrollbalken aufstellt.
- Der Ursprung einer Zieh-Geste wird **einmal beim Druck** festgehalten und nie
  aus dem aktuellen Wert neu berechnet. Ein Regler baut sich bei jeder
  Wertaenderung neu auf; die Inversion, die Review-Gate 7 im Scrollbalken
  gefunden hat, waere hier der Normalfall und kein Grenzfall.
- Eine Auswahl faellt an der **Position des Loslassens** und nicht an der des
  Drucks, und ein gezogenes Loslassen wird nicht abgelehnt. `DragSlop` sind
  8 logische Pixel, auf dem Zielpanel etwa 1,3 Millimeter: ein Finger, der
  beim Abheben abrollt, verliert die Auswahl sonst ganz. Umschliessende
  Scrollflaechen leiden nicht darunter, weil ein Scroller den Zeiger schon
  bei der Bewegung an sich nimmt und der Entzug das Steuerelement abbricht.
- Jede Animation hat eine Frist und endet. Die einzige Ausnahme ist die
  unbestimmte Fortschrittsanzeige, die sich aus ihrem eigenen Painter
  erneuert. Ihr Preis gehoert in die Dokumentation der Komponente, und zwar
  richtig formuliert: gift verwirft beim Zeichnen nichts, was ausserhalb des
  Sichtfelds liegt. Die Anzeige haelt das Geraet wach, solange sie
  **gemountet** ist — Wegscrollen aendert daran nichts, nur das Entfernen
  aus dem Baum.

### Schritt 10: Beispiele

Liquid Glass mit Animation, Persistenz mit Eingabefeld. HEIF nach
Abschnitt 22 ist unabhaengig und kann jederzeit vorgezogen werden.

## 24. Dateiauswahl, virtuelle Liste und Sheet

Angefordert nach der zweiten Lieferung: eine Dateiauswahl. Wie in
Abschnitt 14 wird das Wachstum hier festgehalten und begruendet, statt nur
im Code zu passieren.

Kein nativer Dialog. Ebitengine hat keinen, ein Kiosk im Vollbild hat oft
keinen Desktop, der einen liefern koennte, und ein nativer Dialog laesst
sich nicht headless testen. Die Auswahl besteht deshalb aus gift-Views und
liest ueber ein `fs.FS`, das die Anwendung uebergibt. Damit bestimmt die
Anwendung, was sichtbar ist, und ein Test reicht ein `fstest.MapFS` herein.
Geschrieben wird nie. Seit Abschnitt 48 gibt es zusaetzlich den Dialog des
Systems, wo ein Desktop da ist; fuer Kiosk und Tests bleibt es bei dieser
Entscheidung.

Drei Bausteine, in dieser Reihenfolge:

- `ui.VirtualList`. `ui.List` baut jede Zeile und hat die in seiner
  Dokumentation gemessene Grenze von etwa 280 Zeilen auf dem Pi 4. Ein
  Verzeichnis mit zehntausend Dateien braucht dasselbe, was die Galerie aus
  Abschnitt 10 fuer Bilder hat: einen Pool, der beim Layout an Eintraege
  gebunden wird. Zeilen sind deshalb Daten (`ui.ListRow`) und keine Views,
  denn ein View wird nur durch einen Build zu einem Knoten. Gemessen: ein
  Scroll-Frame kostet 2,3 µs und alloziert nichts, bei tausend wie bei
  hunderttausend Eintraegen. Dafuer kam `LayoutContext.SetChildLabel` in den
  Kern, damit ein recycelter Knoten den Namen des Eintrags traegt, den er
  gerade zeigt.
- `ui.Sheet`, aus den Teilen von `ui.Modal`: Scrim, Fokusfalle, Ebene, dazu
  ein Panel, das von der Unterkante hereinfaehrt. Escape kommt ueber
  `KeyFallback` an, auch wenn auf dem Touchscreen nichts fokussiert ist.
  Ziehen zum Schliessen gibt es nicht.
- `ui/filepicker` mit den Modi Open, OpenMulti, Directory und Save. Ein
  Verzeichnis wird ausserhalb der UI-Goroutine gelesen. Dafuer kam
  `Token.Post` in den Kern, das Muster aus Abschnitt 5 in einem Aufruf. Eine
  Liste, die ankommt, nachdem die Person weitergegangen ist, wird verworfen.

Bewusst nicht enthalten: Vorschaubilder in der Dateiliste, eine Liste von
Orten wie Laufwerken, das Beobachten eines Verzeichnisses und eine
Auswahl ueber mehrere Verzeichnisse hinweg.

## 25. Video: ein integrierter Player

Stand 2026-10-30. Die ersten Unterabschnitte sind die Vorarbeit mit dem
Prototyp `cmd/gift-videoproto`; "Umsetzung in gift" am Ende beschreibt, was
daraus in `render`, `backend/ebiten`, `video` und `ui/videoplayer` geworden
ist. Angefordert fuer ein
Folgeprojekt: ein Videoplayer mit Ton, dessen API an AVPlayer und SwiftUIs
`VideoPlayer` angelehnt ist, ohne cgo, mit dem Raspberry Pi 5 unter
Raspberry Pi OS als erstem Ziel. Erwartet werden H.264 und H.265 in PAL
(4:3 und anamorph 16:9), HD und Full HD bei 25, 30, 50 und 60 fps.

Die Machbarkeitspruefung baute und mass:

- `video/ffmpeg`: Demuxer, Video- und Audiodecoder ueber das FFmpeg des
  Systems, per purego geladen.
- `video`: ein Player mit A/V-Clock, Seek und Ton als `io.Reader`.
- `cmd/gift-videoproto`: Ebitengine direkt, ohne gift-Views, mit
  YUV-Shadern und Messausgabe.

### Entscheidung: das FFmpeg des Systems, per purego

Das Muster ist dasselbe wie bei `asset/turbojpeg` (Abschnitt 22):
dlopen ueber purego beim ersten Gebrauch, ohne Bibliothek meldet der Player
`ErrUnavailable`, und nichts sonst bricht. Gebunden werden libavformat,
libavcodec, libavutil und libswresample. Raspberry Pi OS bringt alle vier
mit, auf dem Mac liefert sie Homebrew (`ffmpeg`).

Verworfen:

- **Codec in reinem Go.** Es gibt keinen brauchbaren H.264- oder
  HEVC-Decoder in Go, und keiner kaeme auf dem Pi an libavcodec mit NEON und
  Frame-Threading heran.
- **WebAssembly-Decoder (wazero).** Kein SIMD auf ARM in der Groessenordnung
  von NEON. Fuer 1080p60 aussichtslos.
- **GStreamer oder mpv.** Beide bringen eigene Ausgabepfade mit, die nicht
  in eine Ebitengine-Textur zeichnen, und eine eigene Thread- und
  Callback-Welt. libmpv mit Render-API braucht einen GL-Kontext, den
  Ebitengine nicht herausgibt.
- **V4L2 direkt.** Waere fuer HEVC moeglich (siehe unten), loest aber weder
  Demuxing noch H.264 noch Ton, und das FFmpeg von Raspberry Pi OS kapselt
  genau diesen Weg bereits.

**Der Preis ist die ABI.** FFmpegs API besteht aus Structs, nicht aus
Accessoren, und deren Offsets wandern zwischen Major-Versionen. Gelesen
werden einige Dutzend Felder (`video/ffmpeg/abi.go`). Fuer jede
Kombination der Majors von libavutil, libavcodec und libavformat gibt es
eine Tabelle, die `testdata/offsets.c` aus den Headern der jeweiligen
Version erzeugt, nie von Hand. Vorhanden sind FFmpeg 5.1 (Bookworm), 6.1
(Ubuntu 24.04), 7.1 (Trixie) und 8.0 (Homebrew). Innerhalb einer Major
haengt FFmpeg nur an, eine Tabelle deckt also alle Minor-Releases ab. Die
Tabelle fuer 7.1 aus den Originalheadern ist identisch mit der, die der Pi
aus den Headern seines rpt-Forks erzeugt; das bestaetigt das Verfahren.
Pixelformate werden zur Laufzeit ueber `av_get_pix_fmt` beim Namen
aufgeloest, weil das Enum zwischen Majors waechst. Callbacks aus FFmpegs
Decoder-Threads nach Go gibt es nicht: `get_format` bleibt der
Standard von libavcodec, der das Hardwareformat von selbst waehlt, sobald
ein Geraet angehaengt ist.

Windows ist wie bei turbojpeg nicht vorgesehen. Getestet ist nur
Linux/arm64 auf dem Pi. Fuer macOS ist der Code geschrieben und
kompiliert (`GOOS=darwin go vet`), lief aber mangels Go und FFmpeg auf dem
Entwicklungsrechner noch nicht.

### Decoder auf dem Pi 5

Der Pi 5 hat **keinen H.264-Decoder** mehr in Hardware, nur noch einen
HEVC-Block (`rpi-hevc-dec`, V4L2 stateless). Das FFmpeg von Raspberry Pi OS
erreicht ihn ueber den Hwaccel `drm` (v4l2-request). H.264 laeuft also immer
in Software. Gemessen auf einem Pi 500 (BCM2712, 4x A76 bei 2,4 GHz,
Trixie, FFmpeg 7.1.5+rpt2), Decoder inklusive Kopie in gifts
Upload-Layout, ohne Ausgabe, Testmaterial siehe unten:

| Datei | Decoder | Bilder/s | Echtzeit |
| --- | --- | --- | --- |
| H.264 1080p60 | Software, 4 Threads | 222 | 3,7x |
| HEVC 1080p60 | Software, 4 Threads | 224 | 3,7x |
| HEVC 1080p60 | Hardware | 342 | 5,7x |
| HEVC 1080p60 10 Bit | Software | 99 | 1,65x |
| HEVC 1080p60 10 Bit | Hardware | 163 | 2,7x |
| H.264 PAL 50i | Software | 848 | 34x |

Software genuegt fuer alle 8-Bit-Faelle der Anforderung. Der
Hardwaredecoder halbiert die CPU-Last bei HEVC und ist fuer 10 Bit noetig.
Er wird mit `Options.HW` angefordert und faellt still auf Software zurueck.

### Ausgabe: YUV bis auf die GPU

Ein Bild bleibt YUV, bis der Shader es umrechnet. Eine CPU-Wandlung nach
RGBA kostete pro Full-HD-Bild mehrere Millisekunden und schickte 8 statt
3 MB je Bild zur GPU. Der Decoder packt Y und die verzahnten
Chroma-Ebenen in **ein** Byte-Slice, das als **eine** RGBA-Textur von
Stride/4 x Hoehe*1,5 mit einem `WritePixels` hochgeladen wird.
Ebitengine kennt nur RGBA8, also nimmt der Kage-Shader die Bytes wieder
auseinander. Zwei Layouts: NV12 fuer 8 Bit, P016 (16 Bit, U und V verzahnt)
fuer 10 Bit. Planares Chroma (yuv420p) wird beim Kopieren verzahnt, eine
Schleife ueber ein Viertel des Bildes.

Drei Erkenntnisse aus der Messung, alle am Pi 5 bei 1920x1080 und 60 Hz:

1. **Verzweigungen und Fetches kosten, nicht die Arithmetik.** Die erste
   Shader-Fassung waehlte das Byte im Texel ueber eine `if`-Kette und holte
   U und V getrennt: rund 11 ms je Full-HD-Konvertierung. Mit
   verzweigungsfreier Auswahl ueber eine Maske und verzahntem Chroma (ein
   Fetch liefert U und V) sind es 6,1 ms mit Nearest-Chroma und 8,7 ms
   bilinear. Gemessen ohne VSync als Differenz zu einem Lauf, der nur das
   letzte Bild blittet (11,3 ms je Frame, Compositor eingeschlossen).
2. **Jeder Vollbild-Durchgang zaehlt** (wie bei `Config.DirectToScreen`
   bereits fuer den Pi 400 festgehalten). Der Weg ueber eine
   RGB-Zwischentextur und Ebitengines Offscreen kostet drei Durchgaenge und
   schaffte nur 43 fps. Konvertieren und Skalieren in **einem** Durchgang
   direkt auf den Framebuffer (`DrawFinalScreen`) erreicht mit VSync
   59,4 fps. Die Reserve ist klein: ohne VSync 15,9 ms je Frame mit
   bilinearem Chroma, 13,1 ms mit Nearest-Chroma.
3. **Beim Hochskalieren dreht sich das um.** Der fusionierte Shader muesste
   Luma selbst bilinear interpolieren, vier Fetches je Pixel des grossen
   Bildes. PAL und HD auf Full HD erreichten so nur 54 bis 57 fps. Hier
   gewinnt der Zwei-Pass-Weg: Konvertierung in Quellaufloesung, dann ein
   Blit mit dem Filter der Textureinheit, ebenfalls direkt auf den
   Framebuffer.

Daraus folgt die Regel des Prototyps (`-mode auto`): Bei Massstab 1 und
quadratischen Pixeln wird fusioniert, sonst zweistufig. Sie gehoert in den
Renderer, nicht in die Anwendung.

Der Upload selbst ist unkritisch: 1,1 bis 1,9 ms CPU je Full-HD-Bild, und
ein Lauf, der jedes Bild hochlaedt und nur blittet, schafft ohne VSync
83,8 statt 88,3 Bilder/s. Das `glFinish` vor `TexSubImage2D`
(Abschnitt 11) faellt also nicht ins Gewicht.

### Ton und Clock

Ton laeuft ueber `ebiten/v2/audio`, darunter oto v3.5: PulseAudio in reinem
Go (auf dem Pi pipewire-pulse), ALSA als Rueckfall per purego. Kein cgo.
Ein Prozess hat genau einen Audio-Kontext mit fester Rate. Der Decoder
resampelt deshalb mit libswresample auf diese Rate (48 kHz) und Stereo
float32. Der Player liefert den Ton als `io.Reader`
(`AudioStream`), der nie blockiert: Fehlt Ton, gibt er Stille aus, und die
Clock haelt an.

Master ist das Audiogeraet. Dessen Position springt aber in den Schritten,
in denen das Geraet Daten holt, und ein Bild, das nach einer springenden
Clock gewaehlt wird, wird bei 60 Hz abwechselnd doppelt gezeigt und
uebersprungen. Die Clock ist deshalb eine Wanduhr, die mit einem
Sechzehntel des Fehlers je Bild an die Audioposition gezogen wird und ab
60 ms Abweichung springt (`video/clock.go`). Gemessen: Bild zu Clock
innerhalb eines Bildes (+-17 ms), Korrekturen unter 10 ms, keine
Audio-Unterlaeufe.

Nach einem Seek gibt der Player einen neuen `AudioStream` aus, weil der
Ton, den das Geraet schon gepuffert hat, zur alten Position gehoert und
sich nur mit dem Geraete-Player verwerfen laesst. Seeks sind bildgenau:
Die Decoder beginnen am Keyframe davor und verwerfen alles vor dem Ziel,
auch innerhalb eines Audio-Frames.

Eine Sperre ist zu beachten: Ebitengine haelt seinen Mutex, waehrend es
`Read` aufruft. Die Position des Geraete-Players darf deshalb nie unter dem
Mutex des Players gelesen werden.

### Messungen der Wiedergabe

Pi 500, Trixie, labwc mit XWayland, 1920x1080 bei 60 Hz, Vollbild, VSync,
`-mode auto`, je 8 bis 10 s. Material: Big Buck Bunny (Blender
Foundation, CC BY 3.0), 1080p60, daraus 30 s ab Minute 1 umkodiert
(x264 `fast` CRF 21, x265 `ultrafast` CRF 24, AAC 160 kbit/s).

| Datei | Decoder | Pfad | Draws/s | spaet | CPU (1 Kern = 100 %) |
| --- | --- | --- | --- | --- | --- |
| PAL 16:9 anamorph H.264 25p | SW | zweistufig | 59,8 | 0 | 17 % |
| PAL 16:9 H.264 50i, Bob | SW | zweistufig | 59,8 | 0 | 18 % |
| HD H.264 50p | SW | zweistufig | 59,8 | 1 | 43 % |
| HD H.264 60p | SW | zweistufig | 59,8 | 2 | 48 % |
| Full HD H.264 60p | SW | fusioniert | 59,4 | 19 | 81 % |
| Full HD HEVC 60p | SW | fusioniert | 59,5 | 2 | 83 % |
| Full HD HEVC 60p | HW | fusioniert | 59,7 | 4 | 45 % |
| Full HD HEVC 60p 10 Bit | HW | fusioniert | 57,6 | 18 | 82 % |
| Full HD HEVC 60p 10 Bit | SW | fusioniert | 48,7 | 102 | 204 % |

„spaet“ zaehlt Bilder, die verworfen wurden, weil schon das naechste
faellig war. Seitenverhaeltnisse (PAL 4:3 mit Pillarbox, 16:9 anamorph
entzerrt) und Farben (BT.601 fuer SD, BT.709 fuer HD, begrenzter
Wertebereich) wurden per Screenshot geprueft, nicht messtechnisch.

Zwei Fallen, die beim Messen auffielen:

- `swayidle` schaltet den Ausgang nach 600 s ohne Eingabe per `wlopm`
  ab. Danach liefert XWayland keine Frame-Callbacks, und jeder Swap mit
  VSync wartet eine Sekunde. **Ein Videoplayer muss den Bildschirmschoner
  waehrend der Wiedergabe sperren** (AVPlayers
  `preventsDisplaySleepDuringVideoPlayback`). Wie das unter labwc aus einem
  XWayland-Fenster geht, ist offen, siehe unten.
- Auf dem Framebuffer des OpenGL-Backends laeuft `dstPos` von unten nach
  oben. Der fusionierte Shader rechnet seine Position deshalb aus den
  Quellkoordinaten der Vertices.

### API

AVFoundations Vokabular, gifts Form. Der Player ist ein Objekt mit
Lebensdauer und gehoert deshalb in den State der Anwendung, nicht in einen
View; der View ist ein Fenster auf ihn.

```go
p, err := video.Open(path, video.Options{HW: true})    // AVPlayer(url:)
p.Play(); p.Pause(); p.Seek(90 * time.Second)          // seek(to:) bildgenau
p.CurrentTime(); p.Duration()                          // currentTime(), duration
p.Status()            // StatusUnknown, StatusReadyToPlay, StatusFailed
p.TimeControlStatus() // Paused, WaitingToPlay, Playing
p.SetVolume(0.8); p.SetMuted(true); p.SetLoop(true)    // AVPlayerLooper light
p.AudioTracks(); p.SelectAudioTrack(1)                 // select(_:in:), audible
p.OnEnd(func() { ... })                                // DidPlayToEndTime

videoplayer.New(p).                    // SwiftUI VideoPlayer(player:)
	Gravity(videoplayer.ResizeAspect). // AVLayerVideoGravity: Aspect, AspectFill, Resize
	CornerRadius(12).
	AutoHide(3 * time.Second)
videoplayer.Surface(p).OnTap(f)        // nur das Bild, fuer eigene Controls
```

Die Komponente liegt in einem Unterpaket von `ui`, wie `ui/filepicker`:
`ui` bleibt ohne Abhaengigkeit auf `video` und damit auf das FFmpeg-Binding.

Bewusst nicht umgesetzt:

- `AddPeriodicTimeObserver`. Die Controls bauen sich ueber einen Token-Tick
  neu auf, viermal je Sekunde, solange sie sichtbar sind und das Video
  laeuft; die Positionsleiste malt sich jeden Frame aus dem Player, ohne
  Build (Abschnitt 11).
- Eine Quelle ueber `asset.Source` statt eines Pfades. libavformat liest
  ueber `AVIOContext` auch aus Go, das braeuchte aber Callbacks aus
  FFmpeg-Threads nach Go, die bisher vermieden sind. Pfade und `file:`-URLs.

### Integration in render und backend/ebiten

- **Ein neuer Ressourcentyp statt `render.Images`.** Ein Bild ist dort
  unveraenderlich, budgetiert und verdraengbar; ein Video ist eine
  Textur, die jeden Frame neu beschrieben wird. Vorschlag:
  `render.Videos` mit `Acquire(w, h, layout)`, `Update(handle, Pixels)` und
  einer eigenen Op oder einem `ImageFormat`, das die YUV-Materialien
  waehlt. Ein Video-Upload je gezeichnetem Frame wird nicht gegen das
  Thumbnail-Budget gerechnet.
- **Zwei Materialien in `backend/ebiten`**, die beiden Shader des
  Prototyps. Die Pfadwahl aus Massstab und Pixelseitenverhaeltnis trifft
  der Renderer. Abgerundete Ecken bekommt das Video wie
  `roundimage.kage` ueber die Abdeckung derselben Distanzfunktion.
- **Fusioniert nur mit `DirectToScreen`.** Ohne liegt immer Ebitengines
  Offscreen dazwischen. Ein Video, das nicht die oberste Ebene ist (ein
  Overlay darueber), braucht ohnehin die Reihenfolge der Display-Liste;
  fusioniert heisst dann nur: kein Zwischenziel fuer die RGB-Wandlung.
- **DrawOnDemand.** Ein spielender Player haelt seinen Knoten ueber
  `Animate` fuer Repaints offen, ein pausierter nicht.
- **Interlaced** wird im Prototyp mit Bob auf 50 Halbbilder je Sekunde
  gezeigt, das Halbbild waehlt die Clock. Fuer bessere Qualitaet waere
  bwdif aus libavfilter die naechste Stufe (weitere Bindung).

### Offen und Risiken

- **10 Bit in Full HD 60p** ist mit Hardwaredecoder knapp (57,6 fps), in
  Software nicht machbar. Der Transfer aus dem SAND-Format des Decoders
  kostet CPU. Naechste Versuche: Transfer in ein 8-Bit-Format, falls das
  rpt-FFmpeg ihn anbietet, oder DRM-PRIME-Frames als dmabuf ohne Kopie, was
  aber an Ebitengine vorbei auf GL-Ebene ginge.
- **Bildschirmschoner.** swayidle wertet das Wayland-Protokoll
  idle-inhibit aus, das ein XWayland-Fenster nicht sprechen kann.
  Kandidaten: `org.freedesktop.ScreenSaver.Inhibit` ueber D-Bus in reinem
  Go, falls labwc oder ein Dienst es auswertet, oder das Kiosk-Image ohne
  swayidle. Muss auf dem Zielimage geklaert werden; auch der umgesetzte
  Player sperrt den Bildschirmschoner noch nicht.
- **Kadenz.** 25p auf 60 Hz zeigt Bilder abwechselnd zwei- und dreimal.
  Das ist systembedingt; ein Kiosk mit PAL-Material sollte den Ausgang auf
  50 Hz stellen. Bei 60p auf 60 Hz verwirft H.264 in Software einige
  Bilder je 10 s (siehe Tabelle); mit Nearest-Chroma sind es weniger
  (13 statt 19 in 8 s). Die Bildwahl koennte sich ausserdem an die
  gemessene VSync-Phase haengen.
- **ABI-Pflege.** Jede neue FFmpeg-Major braucht eine Tabelle. Ohne
  Tabelle meldet das Paket `ErrUnavailable`, es liest nie mit falschen
  Offsets.
- **Recht.** H.264 und H.265 sind patentbelastet, wie HEIF (Abschnitt 22).
  gift liefert keinen Codec aus, decodiert wird mit dem FFmpeg des Systems.
  Ob und welche Lizenzen der Betreiber eines Geraets braucht, klaert er
  selbst. Dies ist keine Rechtsberatung.
- **Nicht betrachtet:** Untertitel, mehrere Tonspuren, HDR, Streaming
  ueber Netz, Wiedergaberaten ungleich 1, Mehrkanal-Downmix-Qualitaet
  (libswresample mischt 5.1 auf Stereo).

### Umsetzung in gift

Der Prototyp ist in gift aufgegangen, mit den Entscheidungen von oben und
drei Korrekturen aus der Messung im echten Framework.

- **Vertrag.** `render.OpVideo` ist eine eigene Op-Art (Bounds, Color,
  CornerRadius und Fit wie bei `OpImage`, Image ist eine Video-Id). Den
  Dienst dazu stellt das Backend als `render.Videos` bereit
  (`Present`/`Resolve`/`Release`), den Ton als `render.AudioOutput`. Beide
  reicht `App.SetVideos` an `PaintContext.Videos` und `PaintContext.Audio`
  weiter, auf demselben Weg wie `Images`. Ein Video ist nicht Teil des
  Bildbudgets und wird nie verdraengt.
- **Backend.** `backend/ebiten/video.go` haelt je Video eine YUV- und eine
  RGB-Textur. Die Pfadwahl aus "Ausgabe" trifft `Renderer.appendVideo` je
  Operation: direkt (ein Bildpixel je Geraetepixel, eckig, ohne Tint,
  progressiv) mit `videodirect.kage`, sonst einmal je neuem Bild nach RGB
  und weiter wie ein Bild, mit Filter, Eckenradius und Tint. Gecachte
  Ebenen vergleichen ein Video ueber einen Stempel, der sich mit jedem
  Bild aendert.
- **Ton.** `audioOutput` oeffnet Ebitengines Audio-Kontext beim ersten
  Strom und nimmt einen vorhandenen; `Config.AudioSampleRate` ist 48 kHz.
  Der Player verwaltet die Geraete-Player selbst (`AttachAudio`) und
  resampelt, falls das Geraet eine andere Rate hat. Ohne Geraet laeuft
  die Clock auf der Wanduhr und der Ton wird im Takt verworfen; das ist
  der Headless-Fall von `gifttest`.
- **Tonspuren.** `ffmpeg.File` listet alle Audiostroeme mit Sprache, Titel
  und Kanaelen (`AVStream.metadata` kam in die ABI-Tabellen) und wechselt
  per `SetAudioTrack`; der Player macht daraus `SelectAudioTrack`, einen
  Seek an die aktuelle Position mit dem Decoder der neuen Spur. Die
  ABI-Tabellen umfassen jetzt auch FFmpeg 9.0 (Homebrew).
- **Komponente.** `ui/videoplayer` bringt `Surface` (nur das Bild) und
  `New` (Bild mit Controls im Stil von iOS): Play/Pause zwischen
  Spruengen von 10 s, Positionsleiste mit verstrichener und
  verbleibender Zeit, Lautstaerke mit Stummschalter, Tonspurmenue.
  Kleinstes Touch-Ziel 44 Pixel, passend fuer 800x480. Die Leiste ist
  ein eigenes Control und kein `ui.Slider`, weil sie das Ende eines Zugs
  kennen muss: waehrend des Ziehens wird viermal je Sekunde gesucht,
  exakt erst beim Loslassen.

Die drei Korrekturen, alle am Pi 5 gemessen, Vollbild 1920x1080:

1. **Kein Hintergrund unter dem Bild.** Mit dem schwarzen Hintergrund der
   Flaeche und dem von `ui.Window` lagen zwei Vollbildfuellungen unter dem
   Video; FullHD 60p schaffte so 49 fps. Die Flaeche fuellt jetzt nur die
   Balken neben dem Bild, und das Beispiel nutzt kein `ui.Window`: 60,0 fps.
2. **Kein Scrim unter den Controls.** Eine durchscheinende Abdunklung des
   ganzen Bildes kostete bei sichtbaren Controls 1 bis 2 fps (58,4 statt
   60). Die Pillen hinter den Controls geben genug Kontrast.
3. **`DirectToScreen` ist Pflicht** fuer FullHD 60p, sonst liegt Ebitengines
   Offscreen dazwischen.

Gemessen mit `cmd/example-video -fullscreen -stats`, je 15 bis 20 s, Werte
nach dem Start:

| Datei | Decoder | Pfad | Controls | Frames/s |
| --- | --- | --- | --- | --- |
| Full HD H.264 60p | SW | direkt | aus | 60,0 |
| Full HD H.264 60p | SW | direkt | sichtbar | 60,0 |
| Full HD HEVC 60p | SW | direkt | sichtbar | 60,0 |
| Full HD HEVC 60p | HW | direkt | sichtbar | 60,0 |
| HD H.264 50p / 60p | SW | konvertiert | sichtbar | 60,0 |
| PAL 16:9 H.264 25p | SW | konvertiert | sichtbar | 60,0 |

Auf dem Mac (FFmpeg 9.0 aus Homebrew, Metal) laufen Binding, Player und
Komponente ebenso; Tests: `video`, `video/ffmpeg` und `ui/videoplayer`
mit einem Testclip von drei Sekunden und zwei Tonspuren
(`video/testdata/bbb.mp4`), `backend/ebiten/video_test.go` fuer die
Pfadwahl. Sie werden uebersprungen, wo FFmpeg fehlt.

### Offen

1. Bildschirmschoner waehrend der Wiedergabe sperren, auf dem Zielimage
   verifiziert.
2. 10 Bit in Full HD 60p (Hardware: 57,6 fps im Prototyp).
3. Untertitel, Wiedergaberaten ungleich 1, Quellen ueber `asset.Source`.
4. GPU-Golden-Tests je Layout und Matrix der beiden Video-Shader.

## 26. Bildbetrachter, Gesten und Multitouch

Angefordert fuer das Folgeprojekt: eine zoombare Bildkomponente, die sich
nahtlos mit der Galerie und dem Asset-Store verwenden laesst, eine
Vollbildvorschau mit Uebergang aus der getippten Kachel, Pinch-Zoom mit
korrektem Verhalten an den Grenzen, horizontales Blaettern, eine vertikale
Wischgeste fuer Karten, Desktop-Bedienung (Mausrad, einblendende Pfeile,
Tastatur), ein zweistufiges Laden fuer die Reaktionszeit auf dem Pi und die
Gestenlogik als eigene, wiederverwendbare Komponenten. Spaeter kommen weitere
Darstellungen hinzu, etwa ein Filmstreifen wie in Lightroom.

### Pakete

| Paket            | Inhalt                                                                         |
|------------------|--------------------------------------------------------------------------------|
| `ui/motion`      | Rubberband, Abbremsen, Projektion, Federn, Glide: geschlossene Formeln der Zeit |
| `ui/gesture`     | Tap, LongPress, Drag, Magnify, Rotate, Hover, Wheel; `On` und `Handle`         |
| `ui/imageviewer` | `Zoomable`, `Viewer` + `Fullscreen`, `Origin`; Zoom-, Pager- und Kartenphysik  |

Dazu im Kern: `Element.MultiTouch`, `MaxTouches`, `EventContext.Retained[T]`
(ein Wert pro Typ und Knoten, die offene Schwester von `ControlState`),
`EventContext.After` und `LayoutContext.After` mit `EventTimer` (Doppeltipp
und Long-Press brauchen Zeitentscheidungen ohne Ereignis) sowie
`App.PointerDownAt`/`MoveAt`/`UpAt` mit Messzeitpunkten. In `ui`:
`ui.Picture` als exportierter Zugang zum gemeinsamen Bilddienst,
`Gallery.ThumbnailFrame`, `Gallery.Conceal`, `GalleryView.OnOpen` und
`Symbol.Draw`. In `asset`: `DiskCacheConfig.MaxSize`. Im Backend:
`render.Pixels.Key` fuer bandweise Uploads, die Texturgrenze aus
`MaxImageSize`, `Config.Textures`, `Config.Touchscreen` und der evdev-Leser.

Die Filmstreifen-Darstellung ist nicht gebaut, aber vorbereitet: `Viewer`
traegt Katalog, Position und Zoom, `Fullscreen` ist nur eine Ansicht davon,
und `Origin` ist eine Schnittstelle, die ein Filmstreifen ebenso erfuellen
kann wie die Galerie.

### iOS als Vorbild: Konstanten und Quellen

| Groesse                       | Wert                                   | Quelle |
|-------------------------------|----------------------------------------|--------|
| Rubberband                    | (1 − 1/(x·0.55/d + 1))·d               | Grant Paul (iOS 6), gist.github.com/originell/6961057 |
| Abbremsen                     | 0.998 / 0.99 pro ms                    | UIScrollView.DecelerationRate, gemessen |
| Ruhepunkt eines Wurfs         | v/1000 · r/(1 − r)                     | WWDC 2018 "Designing Fluid Interfaces" |
| Schwelle einer Geste          | 10 pt                                  | ebenda; SwiftUI `DragGesture(minimumDistance: 10)` |
| Zurueckfedern                 | kritisch gedaempft, ca. 10 rad/s       | ScrollMechanics (k = 100); natives Setzen ~0.63 s laut Flutter-Issue 181752 |
| Zoom ueber die Grenzen        | Rubberband auf log(Zoom)               | iOS dokumentiert nur "animates just past these limits"; Herleitung hier |
| Anker beim Pinch              | p = (offset0 + c0)/s0, offset = p·s − c | Standardherleitung, Verhalten beobachtet |
| Doppeltipp                    | auf Fuellen, mindestens 2×, um den Tipp | iOS 18 fuellt; MWPhotoBrowser (min+max)/2 |
| Seitenabstand                 | 20 pt                                  | MWPhotoBrowser, Photos nicht verifiziert |
| Seitenwechsel                 | Wurf ueber 400 px/s, sonst halbe Seite | Flutter PageScrollPhysics |
| Wischen zum Schliessen        | Start bei ty > 0 und \|ty\| > \|tx\|, Fortschritt ty/(H/2), Schliessen bei 1200 pt/s oder 33 % | Apple-Beispiel PhotoTransitioning (2016) |

Die Erkenner laufen nebeneinander wie SwiftUIs simultaneous gestures, mit drei
Regeln: ein Tap wartet auf das Scheitern eines Taps hoeherer Zahl (UIKits
require-to-fail), ein ausgeloester Long-Press nimmt den Taps den Druck, und
ein Tap scheitert bei derselben Distanz, bei der ein Drag beginnt.
`ShouldBegin` entspricht `gestureRecognizerShouldBegin`. Ein Drag folgt wie
UIKits Pan-Erkenner dem Schwerpunkt aller Finger; die Translation springt
nicht, wenn ein Finger dazukommt oder geht.

### Zweistufiges, eigentlich dreistufiges Laden

1. Vorschau in `PreviewSize` (256 logische Pixel): die Groesse der
   Galeriekacheln, also beim Oeffnen aus der Galerie bereits im CPU-Cache und
   im ersten Frame des Uebergangs sichtbar. Sonst decodiert libjpeg-turbo bei
   1/8 aus den DC-Koeffizienten der 8×8-Bloecke — die "Makrobloecke". Die
   Entropie-Decodierung aller Koeffizienten bleibt bei Baseline-JPEG
   unvermeidlich; IDCT und Farbwandlung entfallen fuer 63 von 64 Werten.
2. Bildschirmgroesse.
3. Beim Zoomen eine groessere Stufe in Zweierpotenzen der Bildschirmgroesse,
   hoechstens `MaxDetail` (4096, die Texturgrenze, die jedes Ziel einhaelt).

Die Leiter des Pipelines braucht dafuer grosse Stufen; der Disk-Cache haelt
Rohpixel und darf sie nicht aufnehmen (`MaxSize`, Standard 1024).

### Touch auf dem Pi

Unter X11/XWayland kommt ein Touchscreen als emulierte Maus an: ein Finger,
keine Zeitstempel, eine Position pro Tick. Das Backend liest deshalb unter
Linux `/dev/input` direkt (Gruppe `input`, Protokoll B, `INPUT_PROP_DIRECT`),
cgo-frei ueber `x/sys/unix`, und ignoriert die emulierte Maus, solange ein
Finger liegt und bis der Cursor sich wirklich bewegt. Nachgebaut nach Android
und iOS:

- Kernel-Zeitstempel auf `CLOCK_MONOTONIC` (`EVIOCSCLOCKID`, direkt nach dem
  Oeffnen, sonst flusht der Kernel mit `SYN_DROPPED`), umgerechnet in die Uhr
  der Bruecke; `Event.Time` ist die Messzeit, Geschwindigkeiten rechnen damit
  (Android VelocityTracker: Ereigniszeiten, Horizont 100 ms, 40 ms Pause
  setzt zurueck).
- Resampling auf den Frame nach `InputConsumer` (libs/input/InputConsumer.cpp):
  Abtastzeit = Framezeit − 5 ms, Interpolation zwischen den umgebenden
  Proben, sonst Extrapolation aus den letzten zwei (2 ms ≤ Δ ≤ 20 ms,
  hoechstens 8 ms und Δ/2). Ein Test belegt den Effekt: 100-Hz-Proben bei
  60 Hz ergeben ohne Resampling Schritte von 20, 20, 10 px, mit Resampling
  gleichmaessig 16,7 px.
- Abweichung von Android: Androids 5 ms setzen Digitizer ab 120 Hz voraus.
  Die Treiber der Pi-Displays pollen alle 17 ms, mit HZ=250 real 20 ms. Fuer
  ein Panel langsamer als 12 ms folgt die Latenz der gemessenen Periode (+3 ms,
  hoechstens 30 ms), damit immer interpoliert wird.
- Ein Finger auf einer leerlaufenden Anwendung hebt die Tickrate sofort an.
- `cmd/gift-touchinject` erzeugt per uinput einen virtuellen
  Multitouch-Bildschirm. Damit sind Tipp, Wischen, Pinch und Doppeltipp auf
  dem Pi 500+ ohne Touchscreen ueber den echten Pfad getestet, einschliesslich
  der emulierten Maus des Compositors.

### Messungen auf dem Raspberry Pi 5

Full HD, 24 Bilder bis 12 Megapixel, libjpeg-turbo, Gestenfolge ueber den
virtuellen Touchscreen (Tipp, vier Seitenwechsel, Pinch auf, Pan, Pinch zu),
`giftmetrics`:

| Stand                                         | p50     | p95     | p99     | max     | Draw-CPU max |
|-----------------------------------------------|---------|---------|---------|---------|--------------|
| erste Fassung, 4 Worker                       | 16,7 ms | 18,2 ms | 26,0 ms | 90,5 ms | 40,8 ms      |
| bandweise Uploads                             | 16,8 ms | 18,2 ms | 23,5 ms | 57,4 ms | 4,4 ms       |
| + 2 Worker, DirectToScreen, Nachbarn im Stillstand | 16,6 ms | 17,4 ms | 20,1 ms | 54,2 ms | 1,9 ms |

Die Ursachen, einzeln protokolliert: ein Bild ueber dem Upload-Budget wurde
in einem Frame hochgeladen (11 MB Bildschirmstufe, 45 MB Detailstufe, 41 ms
Draw). Jetzt wird es in Zeilenbaendern ueber mehrere Frames hochgeladen
(`render.Pixels.Key`), ohne API-Aenderung, weil die Bruecke ohnehin weiterzeichnet,
solange ein Upload aussteht. Das Anlegen einer bildschirmgrossen Textur
kostet den V3D dennoch rund einen Frame, gleich wie klein das erste Band ist;
deshalb bereitet der Betrachter die Nachbarseiten nur vor, wenn nichts sich
bewegt. Vier Decoder auf vier Kernen verdraengen die Frameschleife (p99
24,2 statt 20,3 ms mit zwei).

### Offen

- Rotation ist erkannt, aber nicht im Betrachter verwendet.
- Kein Neuaufsetzen nach `SYN_DROPPED` ueber `EVIOCGMTSLOTS`; liegende Finger
  werden gehoben.
- Der Touchscreen wird dem Monitor des Fensters zugeordnet; gedrehte Displays
  und mehrere Monitore sind nicht behandelt.
- Tiefes Zoomen ueber 4096 Pixel braeuchte Kacheln (Tiles); `MaxDetail`
  begrenzt bis dahin.
- Ein Texturpool fuer gleich grosse Bilder koennte die Anlegekosten beim
  Blaettern durch eine Kamerarolle ganz vermeiden.
- Trackpad-Pinch auf dem Mac liefert GLFW nicht; dort zoomen Mausrad, Tasten
  und Doppelklick.
- Der Filmstreifen ist nicht gebaut.

## 27. Menues, Kontextmenues und Popover

Nach dem Abgleich mit iOS (Abschnitt 26 ff.) als erste fehlende Bausteine
gewaehlt, weil sie die Grundlage fuer Menue-Picker, Auswahllisten und spaetere
Popups sind.

### Die oberste Ebene im Kern

Ein Menue an einem Knopf tief im Baum kann kein gewoehnliches Kind seines
Knopfs sein: ein Scrollcontainer schneidet es ab, spaeter gezeichnete
Geschwister ueberdecken es, und ein Tipp daneben trifft, was darunter liegt.
`ui.Modal` loest das, indem es den Bildschirm umhuellt; fuer ein Steuerelement
ist das die falsche Form. Deshalb gibt es `Element.Overlay`: ein Knoten erklaert
eine Ansicht, der Kern haengt sie in eine oberste Ebene als zweites Kind der
Wurzel, vollflaechig, zuletzt gezeichnet und zuerst getroffen. Die Erklaerung
gehoert dem Knoten (SwiftUIs `.popover(isPresented:)`), wird mit ihm neu gebaut,
verschwindet sofort mit ihm oder wenn er verborgen wird, und die Ebene existiert
nur, solange etwas praesentiert wird. `LayoutContext.Presenter` liefert das
Rechteck des Ausloesers; bewegt er sich im laufenden Layout, wird die Ebene im
selben Update noch einmal gelegt. `Element.OverlayExit` laesst eine
zurueckgezogene Ebene ohne Eingabe nachlaufen, damit sie wegschrumpfen kann.

Dazu: `EventContextMenu` fuer die sekundaere Maustaste (sie tat bisher nichts),
`EventContext.Capture(id)` und ein `EventLongPress`, der zu den Vorfahren
durchgereicht wird und waehrenddessen `StealPointer` erlaubt. So sieht ein
Kontextmenue um einen Knopf den Long-Press, den der Knopf nicht nutzt, und nimmt
ihm den Finger, damit das Loslassen kein Tipp mehr ist. Niemand im Repository
hatte `EventLongPress` bisher verarbeitet.

### iOS als Vorbild

| Groesse              | Wert                                          |
|----------------------|-----------------------------------------------|
| Menuebreite          | 250 pt                                        |
| Zeilenhoehe          | 44 pt, Titel 17 pt, Symbol hinten 20 pt       |
| Abschnitte           | Haarlinie, 16 pt eingerueckt, 13 pt hoch (iOS 26), Ueberschrift 13 pt |
| Hervorhebung         | eingerueckt 6 pt, Radius 7 pt, konzentrisch zur Karte |
| Eckenradius          | 13 pt                                         |
| Pfeil                | 10 pt hoch, 20 pt breit                       |
| Abstand zum Rand     | 8 pt                                          |
| Long-Press           | 0,5 s (`LongPressDelay`)                      |
| Auswahl              | Druecken, Wischen, Loslassen ohne zweiten Tipp |

Das Menue erscheint beim Druck, unter oder ueber dem Knopf, buendig mit
dessen vorderer Kante, und waechst mit einer leicht ueberschwingenden Feder aus
der naechsten Ecke; das Popover waechst aus seiner Pfeilspitze. Ein
Kontextmenue nach Long-Press dunkelt das Fenster um den Inhalt ab; das Loch
folgt dem Eckenradius des Inhalts, gezeichnet als ein einziger, sehr breiter
abgerundeter Ring. Der Pfeil ist ein um 45 Grad gedrehtes Quadrat, dessen
innere Haelfte die Karte verdeckt; ein Dreieck-Primitiv gibt es nicht.

### Offen

- Kein Weichzeichnen hinter dem Kontextmenue wie bei iOS; nur Abdunkeln. Die
  Glass-Materialien koennten es, kosten aber auf dem Pi.
- Kein Hochheben (Skalieren) des Inhalts beim Long-Press.
- Keine Untermenues.
- Ausblenden ist ein Schrumpfen ohne Ueberblenden des Inhalts, weil gift keine
  Gruppen-Deckkraft hat.
- Ein Menue, das hoeher als das Fenster ist, wird abgeschnitten statt
  gescrollt.

## 28. Wheel-Picker, Datums- und Uhrzeitrad

Der zweite Baustein aus dem Abgleich mit iOS. Ein Rad ist auf einem
Touch-Kiosk der natuerlichste Picker: drehen, werfen, anhalten, nichts tippen.

- `ui.WheelPicker` mit beliebig vielen `ui.Wheel`-Spalten; die Zeilen liegen
  auf einem Zylinder (Lage R·sin θ, θ = d/R, R halbe Hoehe), werden nach aussen
  perspektivisch kleiner (0,7 + 0,3·cos θ) und blassen ueber zwei Verlaeufe in
  den Hintergrund aus; ein Band hinterlegt die Auswahl ueber alle Spalten.
- Nur vertikales Stauchen war die erste Fassung. Der Glyphen-Renderer rastert
  dann kleiner, behaelt aber die Laufweite, und die Zeilen erscheinen gesperrt;
  gleichmaessiges Skalieren hat das Problem nicht.
- Physik: Rubberband an den Enden (`motion.Band`), ein Wurf wird mit Apples
  Projektion (0,998/ms) auf eine Zeile gerundet und mit einer kritisch
  gedaempften Feder dorthin gebracht, also ohne Ueberschwingen; ein Finger auf
  einem drehenden Rad haelt es an; Tipp auf eine Zeile, Mausrad zeilenweise,
  Pfeile, Bild auf/ab, Pos1/Ende.
- `OnChange` meldet beim Loslassen die Zeile, auf der das Rad zur Ruhe kommt;
  eine von der Anwendung gesetzte Auswahl dreht das Rad auf kuerzestem Weg.
- `ui.DateWheel` (Tag, Monat, Jahr; Reihenfolge, Monatsnamen, Bereich,
  Monatslaengen) und `ui.TimeWheel` (Stunde, Minute, Minutenintervall) sind
  daraus gebaut. Zyklisch drehen Tag, Monat, Stunde und Minute.

Offen: 12-Stunden-Uhr mit AM/PM, Lokalisierung ueber die Monatsnamen hinaus,
eine Tonrueckmeldung beim Weiterrasten.

## 29. Kalender

Der grafische DatePicker von iOS, als Gegenstueck zu den Raedern.

- `ui.Calendar`: Kopfzeile mit Monat und Jahr, Pfeile fuer den vorigen und den
  naechsten Monat, Wochentagszeile, sechs Wochen in festen Zeilen von 44 pt,
  damit die Hoehe beim Blaettern nicht springt. Der gewaehlte Tag liegt in
  einem Kreis der Akzentfarbe, heute ist in der Akzentfarbe geschrieben, Tage
  ausserhalb des Bereichs sind grau und nehmen keinen Tipp an; `Marked` setzt
  einen Punkt unter Tage mit Terminen.
- Blaettern wie im Bildbetrachter: drei Monate liegen nebeneinander, ein Wisch
  verschiebt sie, ein Wurf ab 400 pt/s oder ein langsamer Zug ueber die Haelfte
  wechselt den Monat, eine kritisch gedaempfte Feder bringt ihn an; an den
  Enden des Bereichs gibt das Rubberband nach. Pfeile, Mausrad (hoechstens ein
  Monat je 200 ms, damit ein Trackpad nicht durch das Jahr rast) und Bild
  auf/ab schieben den neuen Monat von seiner Seite herein.
- Ein Tipp auf den Titel ersetzt Raster, Wochentage und Pfeile durch ein Monats-
  und ein Jahresrad (`ui.WheelPicker`); der Chevron dreht nach unten.
- Tastatur: Pfeile verschieben den gewaehlten Tag um einen Tag oder eine
  Woche, der angezeigte Monat folgt ihm.
- Der angezeigte Monat ist Zustand der Komponente, nicht der Anwendung: Blaettern
  waehlt nichts.

Offen: Wochennummern, Bereichsauswahl (von–bis), Lokalisierung der
Wochentage ueber `WeekdayNames` hinaus, eine Hoehe, die der Zahl der Wochen
folgt.

## 30. SecureField

Ein `TextField` mit Maske, als Gegenstueck zu SwiftUIs SecureField.

- `ui.SecureField(ed)` liefert ein `TextFieldView` mit gesetztem Schalter;
  Editor, Bindung, Callbacks, Aussehen, Fokus und Bildschirmtastatur bleiben
  dieselben. `Revealed` zeigt den Klartext (Augen-Knopf), `ShowsLastCharacter`
  das zuletzt getippte Zeichen fuer `SecureRevealDuration` (1,5 s) oder bis
  zur naechsten Eingabe; Standard ist der Schalter der Bildschirmtastatur,
  also an auf dem Kiosk und aus auf dem Desktop wie bei macOS.
- Gesetzt wird statt jedes Zeichens eine Ziffer „0“ als Zelle, gezeichnet wird
  statt ihres Glyphs ein Kreis von 0,38 em: der Punkt von U+2022 ist in den
  meisten Schriften klein und eng, und es gibt keine Laufweite im Textsatz.
  Die Ziffer hat in jeder Schrift etwa 0,55 em, das ist die Teilung von iOS.
  Caret, Auswahl und Klick laufen ueber eine Abbildung der Byte-Offsets
  zwischen Dokument und Maske.
- Kopieren und Ausschneiden tun nichts, Einfuegen geht (Passwortmanager).
  Keine Woerter: Doppelklick waehlt alles, Wortsprung geht an die Enden.
- Der gemeldete Wert (Barrierefreiheit, giftauto) ist die Maske, nie der
  Klartext.

Offen: das Leeren beim erneuten Bearbeiten, das UIKit fuer sichere Felder
macht, und ein Hinweis auf eingerastete Feststelltaste.

## 31. TextArea

Das mehrzeilige Textfeld, Punkt 5 der iOS-Liste. Der Name `TextEditor` ist
bei gift das Modell (Text, Caret, Auswahl), deshalb heisst die Ansicht
`ui.TextArea`; sie arbeitet auf demselben Modell wie `TextField`.

- Umbruch an der Breite, harte Umbrueche mit Enter; Einfuegen behaelt Zeilen,
  macht aus CR/CRLF/LS/PS ein `\n` und aus Tab vier Leerzeichen.
- Hoehe `Lines(min, max)`: waechst mit dem Text von min bis max Zeilen (0 =
  ohne Grenze), danach scrollt das Feld selbst (Rad, Finger, Caret im Blick,
  Ziehen ueber den Rand); ein schmaler Indikator rechts waehrend des Scrollens.
- Zeilengeometrie aus dem Absatz: `Line.Start/End` umfassen beim weichen
  Umbruch die Leerzeichen, beim harten liegt der Umbruch *zwischen* End und
  dem naechsten Start (der Kommentar im Textpaket behauptete das Gegenteil und
  ist korrigiert). Der Offset am weichen Umbruch ist zweideutig; eine
  Affinitaet (`up`) haelt ihn am Ende der oberen Zeile, wenn End oder ein
  Klick hinter das Zeilenende ihn dorthin gesetzt hat.
- Enter beginnt eine Zeile; mit der Shortcut-Taste ruft es `OnSubmit` auf,
  ohne `OnSubmit` bleibt es ein Zeilenumbruch.
- Tasten: hoch/runter mit gemerkter Spalte, Bild hoch/runter um die
  sichtbaren Zeilen, Pos1/Ende auf der Bildschirmzeile, mit der
  Shortcut-Taste an die Enden des Texts; Dreifachklick waehlt den Absatz.
- Zeiger: Die Maus waehlt beim Ziehen in jede Richtung aus; ein Finger, der
  senkrecht beginnt, scrollt (das Feld, sonst das Formular). Ein Finger setzt
  den Caret erst beim Loslassen, wie bei iOS, damit Scrollen ihn nicht
  versetzt. Die Unterscheidung nach Geraet ist moeglich, seit der Pi das
  Panel als Touch liest.

Offen: Undo, Schwung beim Scrollen mit dem Finger, Umbruch ueberlanger
Woerter, Auswahlgriffe fuer Touch.

## 32. Stepper, Suchfeld, Seitenpunkte, Toast

Punkt 6 der iOS-Liste: kleine Controls, die ein Kiosk staendig braucht.

- `ui.Stepper` wie UIStepper: 94 x 32 pt, Minus und Plus durch eine
  Haarlinie getrennt; ein Schritt schon beim Aufsetzen, gehalten nach 0,5 s
  zehnmal, nach 2 s zwanzigmal je Sekunde (`EventContext.After`; der
  Frametakt macht 50 ms zur feinsten Stufe). Am Ende des Bereichs wird die
  Haelfte grau, `Wraps` springt zum anderen Ende; Schritte liegen auf dem
  Raster ab dem Minimum, damit zehn Zehntel genau 1 ergeben.
- `ui.SearchField`: ein `TextField` in der Kapsel von UISearchBar (36 pt,
  Radius 10), Lupe und Loeschknopf selbst gezeichnet (die Symbolpakete
  importieren `ui`). Der Loeschknopf traegt `Element.PreservesFocus`, damit
  Fokus und Bildschirmtastatur bleiben; Escape leert, im leeren Feld geht
  Escape weiter nach aussen.
- `ui.PageControl` wie UIPageControl: Punkte 7 pt, Teilung 16 pt; Tipp neben
  den aktuellen Punkt blaettert, ein Finger entlang der Punkte scrubbt (der
  Gestenzustand ist `Retained`, weil jede Seite neu baut), senkrechte Zuege
  bleiben dem Container. `Capsule` legt die Punkte weiss auf eine dunkle
  Kapsel fuer Bilder.
- `ui.Toast`: Kapsel mit Symbol, Titel, Untertitel in der Top-Ebene, faellt
  von oben (oder unten) mit einer Feder herein, bleibt 2 s
  (`LayoutContext.After`), laesst sich zur Kante wegwischen, haelt unter dem
  Finger. Die Ebene ist fenstergross, aber ohne Interactor, damit ein Tipp
  neben der Kapsel durchgeht.

Offen: Stepper mit Wertanzeige wie SwiftUIs Stepper mit Label, eine
Abbrechen-Taste am Suchfeld, viele Seiten mit schrumpfenden Randpunkten, eine
Warteschlange fuer mehrere Toasts.

## 33. Wisch-Aktionen und Pull-to-Refresh

Punkt 7 der iOS-Liste: die beiden Gesten einer iOS-Liste.

- `ui.Swipe(row).Trailing(...).Leading(...)`: die Zeile laesst sich seitlich
  ziehen und deckt Aktionen auf (mind. 74 pt, Symbol ueber Titel, grau,
  destruktiv rot, eigene Toenung). Ueber die Haelfte oder mit Wurf bleibt sie
  offen, ein Tipp auf eine Aktion fuehrt sie aus und schliesst. Ganz
  durchgezogen waechst die erste Aktion ueber die Zeile und laeuft beim
  Loslassen. Die Richtung entscheidet die Summe der Bewegungen innerhalb der
  Schwelle, die von einem Knopf in der Zeile zu ihr aufsteigen; senkrecht
  bleibt der Liste. Geschwindigkeit verfaellt nach 50 ms Stillstand.
- Offen haengt die Zeile vier unsichtbare Faenger um ihre Aktionen in die
  Top-Ebene: ein Tipp anderswo schliesst nur, wie bei iOS. Der offene Zustand
  ist Komponentenzustand, damit Oeffnen und Schliessen die Faenger an- und
  abbauen.
- Pull-to-Refresh: im Kern `ScrollInfo.Overscroll` und
  `ScrollSpec.LeadingHold`, eine Ruhelage hinter dem oberen Ende, zu der die
  Feder des Gummibands statt zu 0 laeuft; ein Finger greift die Inhalte dort,
  wo sie sich zeigen (`rubberInverse`). `ScrollView.Refreshable` loest bei 70 pt
  noch waehrend des Ziehens aus und haelt 56 pt; der Spinner hat die acht
  Speichen von UIActivityIndicatorView, beim Ziehen erscheinen sie einzeln.

Offen: Pull-to-Refresh fuer `VirtualList`, das Auslaufen einer geloeschten
Zeile nach links wie bei iOS, Aktionen per Tastatur.

## 34. Boegen: Ring, Messanzeige, kreisfoermiger Slider

Punkt 8 der iOS-Liste. Die Display-Liste kannte nur Rechtecke, abgerundete
Rechtecke, Glyphen und Bilder.

- `render.OpArc`: der Bogen des Inkreises der Bounds, StrokeWidth breit, mit
  runden Enden, Start und Ueberstreichung im Uhrzeigersinn ab zwoelf Uhr.
  Die Winkel stehen als `MaterialArc` in der Material-Seitentabelle, damit
  `Op` bei 72 Byte bleibt.
- Im Backend ist der Bogen ein Fall desselben Shape-Shaders: ein negativer
  erster Slot markiert ihn (minus Radius der Mittellinie, halbe Breite,
  Start, Ueberstreichung, alles in Geraetepixeln), die Distanzfunktion ist
  Inigo Quilez' Bogen im Rahmen der Bogenmitte. Ein Quad, derselbe Draw-Call
  wie alles andere; GPU-Test `TestAnArcCoversItsSweepWithRoundEnds`.
- `ui.ProgressRing` (mit Federung zum neuen Wert, `Indeterminate` ist der
  Speichen-Spinner, jetzt mit Pull-to-Refresh geteilt), `ui.Gauge` (offen wie
  ein Tacho oder geschlossen als Kapazitaet, Beschriftung in der Mitte und an
  den Enden), `ui.CircularSlider` (Knopf des Sliders, Ziehen entlang des
  Rings, haelt an den Enden der Luecke, Tasten und Rad).

Offen: Farbverlauf entlang eines Bogens (Apples Gauge mit Gradient), Skalen-
striche, Wertmeldung fuer Anzeigen ohne Interactor.

## 35. Farbwaehler

Punkt 9 der iOS-Liste.

- Waagerechte Verlaeufe im Renderer: `GradientParams.Horizontal`,
  `render.HorizontalGradient`; die Eckfarben der Quads folgen x statt y, die
  GPU interpoliert wie bisher. GPU-Test von links nach rechts.
- `ui.ColorPicker` wie UIColorPickerViewController, 320 pt breit: Raster
  (Grautoene, zwoelf Farbtoene von dunkel bis blass), Spektrum (sechs
  waagerechte Verlaeufe zwischen Primaer- und Sekundaerfarben, darueber weiss
  nach oben und schwarz nach unten, neun Quads, exakt) und Regler fuer Rot,
  Gruen, Blau mit Spuren von Kanal 0 bis voll; Deckkraft ueber Schachbrett,
  Vorschau und Hex-Feld, das beim Tippen uebernimmt. Runde Ecken von Raster und
  Spektrum ueber eine Ringmaske in der Hintergrundfarbe, weil es keinen runden
  Clip gibt.
- `ui.ColorWell` wie das Feld von SwiftUIs ColorPicker: Farbe in einem Ring
  aus 24 Boegen aller Farbtoene, oeffnet den Waehler im Popover.
- `ui.HexColor` und `ui.ParseHexColor` fuer #RGB, #RRGGBB, #RRGGBBAA.
- Nachgezogen: Die Demos von Waehler und Feld lasen ihre Farbe beim Bauen mit
  `State.Get` statt `ctx.Read`, abonnierten sie also nicht; `c.Set` speicherte
  die neue Farbe, aber nichts baute neu, der Waehler wirkte tot. Demos und
  Beispiele lesen jetzt mit `ctx.Read`. Raster, Spektrum und Kanalregler
  merken sich den Griff wie `ui.Slider` in `ControlState.Grabbed` statt
  `Interaction().Pressed` zu lesen, das ausserhalb erlischt: die Bewegung ging
  dann an die umgebende Scroll-Ansicht, die den Zeiger nahm und scrollte.

Offen: gespeicherte Farben und Pipette von iOS, Display-P3, Spektrum fuer
Farben, die weder volle Helligkeit noch volle Saettigung haben (die Lupe
steht dann naeherungsweise). Deckkraft 0 verliert den Farbton (`#00000000`),
weil `Color` vormultipliziert ist; iOS behaelt ihn.

## 36. Neue Kitchen Sink, Showcase und Video mit Dateiauswahl

Die alte Kitchen Sink (vier Tabs, Stand der fruehen Arbeitspakete) ist durch
eine strukturierte ersetzt, die jede Komponente zeigt.

- Die Komponenten-Demos der Doku sind aus `docs/gallery` (package main) nach
  `internal/showcase` gezogen und eine Bibliothek: `All`, `Lookup`, `Groups`,
  `Samples`, je Demo `Title` und `Summary` aus den Doku-Seiten. Die Galerie,
  das Capture-Tool und die Kitchen Sink nutzen dieselben Demos; Hugo haengt
  das Verzeichnis weiter als `assets/gallery` ein. Ein Test baut und zeichnet
  jede Demo in ihrer Groesse.
- Kitchen Sink: Liste nach Abschnitten der Doku mit Suche, daneben die
  Komponente mit Titel, Satz und ihrer Demo auf einer Buehne in ihrer Groesse;
  unter 900 pt Breite wird die Liste zur Wurzel eines NavigationStack. Den
  Wechsel meldet der Layouter der beiden Fenster ueber einen Knoten-Timer
  (`LayoutContext.After`), weil ein Layout keinen State schreiben darf. Jede
  Demo ist eine eigene Komponente mit ihrem Namen als Schluessel. Schalter fuer
  Bildschirmtastatur und dunkles Design.
- Neu im Kern: `Context.OnUnmount(name, fn)`, laeuft beim Abbau einer
  Komponente vor dem Verwerfen ihres States; die Video-Demo schliesst damit
  ihren Player.
- Der Testclip liegt jetzt in `internal/sampleclip` und ist eingebettet
  (`sampleclip.Path`), damit Kitchen Sink, Galerie und Video-Beispiel ihn
  ueberall finden.
- Video-Beispiel: ohne `-file` die Dateiauswahl ueber dem Home-Verzeichnis
  (`-dir`), `-sample` fuer den eingebetteten Clip; `videoplayer.OnClose` setzt
  einen Schliessen-Knopf oben links, der zur Auswahl zurueckfuehrt.

## 37. Karten: eine Kartenansicht nach dem Vorbild von MapKit

Status: gebaut am 31.10.2026 in den Schritten M1 bis M7; was davon abweicht,
was gemessen wurde und was offen ist, steht in "Umsetzung und Messungen" am
Ende des Abschnitts.

Angefordert: eine eigene Kartendarstellung wie MapKit. Einsatz sind
klassische POI-Marker, vor allem aber Fotos mit Geokoordinaten wie in der
Karte der iOS-Fotos-App: beim Pinch-Zoom verschmelzen Fotocluster oder brechen
auseinander, was die Zahl der gezeichneten Dinge begrenzt und die Karte
lesbar haelt. Was ausserhalb des Sichtbaren liegt, wird nie gezeichnet. Als
zweites Szenario das Wetter als quasi dreidimensionale, parallaxe Ebenen
ueber der Karte: Wolken, Niederschlag, Wind.

### Datenquelle: OpenStreetMap ja, die Kachelserver der OSMF nur zum Entwickeln

OSM ist die richtige Datenbasis: weltweit, aktuell, frei unter ODbL. Pflicht
ist die sichtbare Namensnennung "© OpenStreetMap-Mitwirkende" auf der Karte,
ueblich unten rechts, nicht hinter einem Schalter und nicht unter
Bedienelementen.

Die Kachelserver der OSM Foundation (`tile.openstreetmap.org`) sind dagegen
keine Produktquelle. Ihre Richtlinie, gelesen am 31.10.2026, verlangt einen
eindeutigen, stabilen User-Agent (generische wie `Go-http-client/1.1` werden
blockiert), Caching nach den HTTP-Headern oder mindestens sieben Tage, und sie
verbietet Bulk-Download, Prefetch-Funktionen und Kachelarchive zur Weitergabe.
Es gibt kein SLA, der Zugang kann ohne Ankuendigung entzogen werden, und fuer
Offline-Karten verweist sie ausdruecklich auf Selbsthosten oder Anbieter, die
das erlauben. Fuer Entwicklung und Handtests passt das, fuer einen Kiosk auf
dem Pi, der auch ohne Netz laufen soll, nicht.

**Entschieden am 31.10.2026:** die Kartenquelle ist hinter einer Naht
abstrahiert, damit der Anbieter bei Bedarf wechseln kann (siehe "Die
Kartennaht"). Begonnen wird mit selbst gehosteten **Vektorkacheln aus OSM im
PMTiles-Format** (Protomaps), zuerst einem Ausschnitt von Oldenburg. Ein
PMTiles-Archiv ist eine einzige Datei, gelesen von der SD-Karte oder per
HTTP-Range-Request von einem beliebigen statischen Webserver, ohne
Kachelserver. Kommerzielle Anbieter (MapTiler, Stadia, Thunderforest) und die
OSMF-Server zum Entwickeln haengen an derselben Naht.

### Datenzugang, geprueft am 31.10.2026

| Quelle                                             | Befund                                                                                       |
|----------------------------------------------------|----------------------------------------------------------------------------------------------|
| OSM-Rasterkacheln `tile.openstreetmap.org`         | erreichbar; PNG 256², `ETag`, `max-age` etwa ein Tag, `stale-while-revalidate` sieben Tage   |
| Protomaps `build.protomaps.com/JJJJMMTT.pmtiles`   | erreichbar; taeglich, 139 GB, `Accept-Ranges: bytes`, Kopf `PMTiles` per Range gelesen      |
| Geofabrik-Extrakte                                 | erreichbar; Rohdaten je Region, nur noetig, falls eigene Kacheln gebaut werden               |
| DWD ICON-D2 (`clcl`, `clcm`, `clch`, `u_10m`, …)   | erreichbar; GRIB2, bz2, auch als regulaeres Lat/Lon-Gitter, nicht nur ikosaedrisch           |
| DWD Radar-Komposit `composite/rv`                  | erreichbar; alle fuenf Minuten ein tar-Archiv                                                |
| Open-Meteo                                         | erreichbar; JSON, global, kommerziell nur mit Abo                                            |
| RainViewer                                         | erreichbar; globale Radarkacheln, Bedingungen des freien Zugangs vor Nutzung pruefen         |

Tests laufen nie gegen das Netz, so wie die Galerie-Goldens ihre Bilder
erzeugen, statt sie einzuchecken: eine synthetische Kachelquelle, die z/x/y
und ein Gitter in jede Kachel zeichnet, ein Katalog von 100 000 Fotos mit
festem Seed in Haeufungen um Staedte, im Test erzeugte Vektorkacheln und
Wetterfelder.

**Der Oldenburg-Ausschnitt** fuer Handtests und Pi-Messungen liegt seit dem
31.10.2026 vor. Er ist nicht eingecheckt, weil ein Auszug der Datenbank unter
ODbL steht, sondern wird mit dem offiziellen Werkzeug von Protomaps geschnitten.
Das Werkzeug ist keine Abhaengigkeit von gift:

```sh
dir="$HOME/Library/Caches/gift/maps"   # Linux: ${XDG_CACHE_HOME:-$HOME/.cache}/gift/maps
mkdir -p "$dir"
go run github.com/protomaps/go-pmtiles@v1.31.2 extract \
    https://build.protomaps.com/20261031.pmtiles "$dir/oldenburg.pmtiles" \
    --bbox=8.05,53.05,8.35,53.23
```

Die taeglichen Builds bleiben nur eine Weile liegen; das aktuelle Datum steht
unter docs.protomaps.com/basemaps/downloads. Abgelegt ist der Ausschnitt unter
`os.UserCacheDir()/gift/maps/oldenburg.pmtiles`, auf dem Mac
`~/Library/Caches/gift/maps`, auf dem Pi `~/.cache/gift/maps`, damit Beispiele
und optionale Tests ihn auf beiden ohne Flag finden.

| Eigenschaft                 | Wert                                                                     |
|-----------------------------|--------------------------------------------------------------------------|
| Groesse                     | 14 MB, 1149 Kacheln, Zoom 0 bis 15, 58 Range-Requests in 5 s            |
| Inhalt                      | Protomaps Basemap 4.15.2, OSM-Stand 31.10.2026 04:00 UTC, MVT, gzip      |
| Ebenen                      | earth, water, landuse, landcover (bis z7), roads, buildings (ab z11), boundaries, places, pois |
| dichteste Kachel (z15, Innenstadt) | 4816 Objekte, davon 2797 Gebaeude und 1730 POIs; rund 50 000 Geometriewerte; 188 KB entpackt |

Die letzte Zeile ist die Grundlage fuer die Rasterzeit im Abschnitt
Vektorkacheln. Zum Selbsthosten genuegt jeder statische Server mit
Range-Unterstuetzung (nginx, Caddy, S3-kompatibler Speicher).

**Vorab zu beheben:** `asset.HTTP` setzt keinen User-Agent und sendet damit
den Go-Standard, den die OSM-Server blockieren. Die Richtlinie verlangt von
einem SDK einen sinnvollen eigenen Standard, der den SDK-Namen und eine URL
nennt, und eine einfache Ueberschreibung. Das betrifft jede HTTP-Quelle in
gift, nicht nur Karten.

### Die Kartennaht: Anbieter austauschbar

Ein Anbieter ist mehr als eine URL: Kachelart, Schema, Zoomgrenzen,
Abdeckung, Namensnennung und ob er Vorausladen erlaubt. All das steht in der
Naht, damit sich die Karte nach dem Anbieter richtet und nicht nach Annahmen:

```go
// Provider liefert die Kacheln einer Karte.
type Provider interface {
    Info() ProviderInfo
    // Tile liefert eine Kachel oder ErrNoTile, wenn es sie nicht gibt
    // (ausserhalb der Abdeckung, leeres Meer); andere Fehler gelten als
    // voruebergehend und werden wiederholt.
    Tile(ctx context.Context, t TileID) (Tile, error)
}

type ProviderInfo struct {
    Kind        TileKind // Raster oder Vector
    Schema      string   // bei Vektor: "protomaps-v4", "openmaptiles", ...
    MinZoom     int
    MaxZoom     int      // darueber wird die letzte Stufe vergroessert
    TileSize    int      // 256 oder 512 logische Pixel
    Bounds      geo.Rect // ausserhalb wird nichts angefragt
    Attribution string
    Prefetch    bool     // darf vorausgeladen werden; die OSMF verbietet es
}

type Tile struct {
    Data     []byte     // PNG, JPEG, WebP oder MVT, entpackt
    Format   TileFormat
    Revision string     // fuer den Cache; leer bei unveraenderlichen Archiven
}
```

| Anbieter                                           | Konstruktor              |
|----------------------------------------------------|--------------------------|
| PMTiles-Datei, selbst gehostet und offline (zuerst)| `maps.PMTiles(path)`     |
| PMTiles per HTTP-Range, selbst gehostet            | `maps.PMTilesURL(url)`   |
| XYZ-Vorlage: OSMF zum Entwickeln, MapTiler, Stadia, Thunderforest | `maps.XYZ(template, info)` |
| synthetisch, fuer Tests                            | `maps.DebugTiles()`      |

Ein PMTiles-Archiv nennt im Kopf, ob es Vektor- oder Rasterkacheln enthaelt;
`maps.PMTiles` meldet die Art danach, ein Raster-Archiv funktioniert also
ebenso.

**Der Stil haengt am Schema, nicht am Anbieter.** Vektoranbieter teilen OSM
als Quelle, aber nicht das Schema: Protomaps nennt seine Ebenen `roads` und
`earth`, OpenMapTiles (MapTiler) `transportation` und `landcover`. Ein
`maps.Style` erklaert, fuer welches Schema er gilt, und die Karte weist einen
Stil fuer ein anderes Schema bei der Konstruktion zurueck, statt eine leere
Karte zu zeigen. Zuerst ein Stil fuer Protomaps v4, hell und dunkel nach dem
Theme von gift. Ein Wechsel zwischen Rasteranbietern kostet also nichts, ein
Wechsel zu einem Vektoranbieter mit anderem Schema einen zweiten Stil.

**Anschluss an die Pipeline.** Ein Adapter macht aus einer Kachel eine
`asset.Source` (ID aus Anbieter und z/x/y, Revision aus der Antwort), damit
Prioritaeten, Budgets und bandweise Uploads ohne Sonderweg gelten.
Rasterkacheln decodiert die Pipeline wie jedes Bild. Fuer Vektorkacheln
bekommt sie eine Decode-Stufe, die statt eines Bildformats MVT mit Stil, Zoom
und Dichte zu Pixeln rastert; Stil und Dichte gehoeren dann in den
Cache-Schluessel. Ob gerasterte Kacheln auf die Platte gehoeren, entscheidet
die Messung: Rastern gegen das Lesen von 1 MiB je Kachel von der SD-Karte.

### Koordinaten und Genauigkeit

- Web Mercator (EPSG:3857), Kacheln im XYZ-Schema, Breite begrenzt auf
  ±85,0511°.
- Weltkoordinaten als float64 im Einheitsquadrat. Eine Kachel hat 256 logische
  Pixel bei ganzzahligem Zoom; der Zoom ist stetig, float64, 0 bis etwa 20.
- float32 reicht nicht: bei Zoom 20 ist die Welt 2^28 Pixel breit, float32 hat
  24 Bit Mantisse. Gerechnet wird in float64 und erst relativ zur Kameramitte
  nach float32 gewandelt, dieselbe Regel wie fuer grosse Dokumentpositionen
  der Galerie (Abschnitt 10).
- In x wiederholt sich die Welt wie bei MapKit: Kacheln modulo 2^z, Marker in
  jeder sichtbaren Kopie.

### Kamera und Gesten

`Camera{Center, Zoom, Heading}`. Eine Neigung (Pitch) ist vorgesehen, aber
nicht Teil dieser Lieferung. Dazu `geo.Region` (Mitte und Spanne) fuer "zeige
diese Koordinaten mit diesen Raendern" wie `MKCoordinateRegion`.

Gesten aus `ui/gesture`, Physik aus `ui/motion`, beides aus Abschnitt 26:

- Verschieben: Drag folgt dem Schwerpunkt der Finger, der Wurf bremst wie
  UIScrollView.
- Pinch: Magnify mit der Ankerformel aus Abschnitt 26, in Weltkoordinaten. Der
  Weltpunkt unter dem Schwerpunkt bleibt unter dem Schwerpunkt. Ueber die
  Zoomgrenzen hinaus Rubberband auf log(Zoom) wie im Bildbetrachter; ein Pinch
  mit Schwung zoomt nach, wie bei MapKit.
- Drehen: Rotate, bisher erkannt, aber ungenutzt, setzt das Heading. Am
  Gestenende rastet es unter etwa 7° auf Nord ein. Ein Kompass erscheint,
  sobald das Heading nicht null ist; ein Tipp darauf dreht nach Norden.
- Doppeltipp: eine Stufe hinein um den Tipp. Zwei-Finger-Tipp: eine Stufe
  hinaus.
- Desktop: das Mausrad zoomt um den Zeiger. Ein Trackpad (`Event.Precise`)
  verschiebt und zoomt mit Strg oder Befehlstaste, weil GLFW das Trackpad-Pinch
  auf dem Mac nicht liefert (Abschnitt 26). Pfeiltasten verschieben, Plus und
  Minus zoomen.
- Programmatisch `SetCamera(c, animated)`. Grosse Spruenge fliegen nach van
  Wijk und Nuij (heraus, hinueber, hinein, wie `flyTo` bei Mapbox), kurze
  federn.

### Kacheln: sichtbare Menge, Ersatz, Budgets

- Die sichtbare Menge ist der Schnitt des Viewports mit dem Kachelgitter, nicht
  seine Bounding-Box. Bei gedrehter Karte ist der Viewport in Weltkoordinaten
  ein gedrehtes Rechteck, und die Bounding-Box enthielte bis zu doppelt so
  viele Kacheln. Gerechnet wird mit einem konvexen Polygon, damit eine spaetere
  Neigung (dann ein Trapez) denselben Code nutzt.
- Kachelstufe z = round(Zoom); die Kachel wird um 2^(Zoom−z) skaliert, also
  zwischen 0,71 und 1,41.
- Nie leer, nie flackernd: fehlt eine Kachel, zeichnet die Karte den
  naechsten fertigen Vorfahren als Ausschnitt (Clip und uebergrosse Bounds,
  wie `OpImage` es vorsieht) oder fertige Kinder. Beim Stufenwechsel bleibt
  die alte Menge stehen, bis die neue vollstaendig ist.
- Kacheln sind `asset.Source`s und laufen durch die vorhandene Pipeline:
  Prioritaet `Visible`, Disk-Cache mit ETag, Decode-Worker, Upload-Budget und
  bandweise Uploads. Prefetch (ein Ring um den Viewport, die naechste Stufe in
  Pinch-Richtung) nur fuer Quellen, die es erlauben; fuer die OSMF ist er aus.
- Texturbudget mit LRU nach letzter Verwendung; eine im laufenden Frame
  gezeichnete Kachel wird nie verdraengt, dieselbe Regel wie im Glyphenatlas.
  Eine 256²-Kachel sind 256 KiB, bei Dichte 2 sind es 1 MiB. Full HD bei
  Dichte 1 zeigt etwa 40 Kacheln; 128 im Budget sind 32 MiB.
- Fuer Rasterkacheln braucht der Render-Vertrag nichts Neues: `OpImage` mit
  Transform und Clip genuegt.
- Risiko Naehte: bei gebrochenem Zoom und Drehung zeigen benachbarte Quads mit
  linearer Filterung haarfeine Kanten. Gegenmittel, im ersten Schritt per
  Golden zu entscheiden: die Abtastung auf die eigenen Texel begrenzen und die
  Ecken einer Stufe gemeinsam rechnen, oder alle Kacheln einer Stufe in eine
  Ebene zeichnen und diese drehen.

### Vektorkacheln

Aus dem PMTiles-Archiv, ohne neue Abhaengigkeit:

- PMTiles v3 lesen: 127 Byte Kopf, gzip-komprimierte Verzeichnisse, Varints,
  Kachel-IDs entlang der Hilbert-Kurve. Quelle eine lokale Datei oder
  HTTP-Range-Requests.
- MVT ist Protobuf; dafuer ein kleiner eigener Decoder. gift hat vier direkte
  Abhaengigkeiten, eine Protobuf-Bibliothek fuer drei Nachrichtentypen waere
  unverhaeltnismaessig.
- Zeichnen zuerst auf der CPU: jede Kachel wird in einem Worker mit dem
  Rasterizer der Icons (`x/image/vector`) in Geraeteaufloesung gerastert und
  laeuft danach als Bild durch dieselbe Pipeline wie eine Rasterkachel, mit
  Budgets, Cache und bandweisem Upload. Kein neuer Render-Op.
- Beschriftungen werden nicht in die Kacheln gebacken, sondern live gesetzt:
  aufrecht bei jeder Drehung, mit Kollisionserkennung nach Prioritaet und
  Einblenden wie bei MapKit. Zuerst Punktbeschriftungen (Orte, POIs) und gerade
  Strassennamen, gebogene spaeter.
- Die Alternative ist ein Render-Op fuer Dreiecke mit einmal je Kachel
  triangulierten Flaechen (earcut): scharf bei jedem gebrochenen Zoom, aber
  eine Erweiterung des Vertrags. Entscheidung nach Messung an der dichtesten
  Oldenburger Kachel (z15, 4816 Objekte): rastert der Pi 5 sie in unter etwa
  15 ms je Kern, bleibt es beim Rastern.

### Punkte, Cluster und Fotos

Wie bei der Galerie besitzt die Anwendung ein langlebiges Objekt, und die View
ist nur die Deklaration darauf: `maps.NewPoints(...)` haelt Index und Cluster,
`maps.View(m).Points(p, ...)` zeigt sie.

**Index und Verfahren.** Hierarchisches Greedy-Clustering nach Supercluster
(Mapbox): von der hoechsten Stufe abwaerts fasst jede ganzzahlige Zoomstufe
die Eintraege der Stufe darueber innerhalb eines Radius in Bildschirmpunkten
zusammen. Die Position eines Clusters ist der gewichtete Schwerpunkt, und
jeder Eintrag merkt sich seinen Elternteil eine Stufe tiefer. Je Stufe ein
statischer k-d-Baum in flachen Arrays wie KDBush. Die Vorberechnung kostet
O(n log n) je Stufe, laeuft in einer Goroutine und wird versioniert
uebernommen wie das Galerie-Layout. Die Bereichsabfrage je Frame allokiert
nicht und haengt an ein Slice des Aufrufers an, der Vertrag aus Abschnitt 10.

**Begrenzte Zahl.** Bei einem Radius von 60 pt zeigt Full HD in der
Groessenordnung von 570 Clustern (Flaeche durch Radius zum Quadrat; das
Greedy-Verfahren garantiert den Abstand nicht exakt), meist weit weniger,
gleich ob der Katalog tausend oder eine Million Fotos hat. Gezeichnete Marker, Thumbnail-Anfragen und Texturen sind
damit von N unabhaengig; das ist der Performance-Gewinn des Clusterns.

**Stufenwechsel mit Hysterese.** Die Clusterstufe folgt dem Zoom, wechselt
aber erst 0,1 hinter der Grenze, damit ein Pinch, der auf der Grenze
verharrt, nicht flackert.

**Verschmelzen und Aufbrechen, animiert.** Weil jeder Eintrag seinen
Elternteil kennt, ist der Uebergang eindeutig. Beim Hineinzoomen starten die
Kinder an der Position des Elternteils und federn an ihre eigene; beim
Herauszoomen fliegen sie in den Elternteil, der am Ende erscheint. Eine
kritisch gedaempfte Feder von etwa 300 ms, `motion.Spring` wie bei der
Bildschirmtastatur. Interpoliert wird in Weltkoordinaten, damit der Uebergang
stimmt, waehrend der Pinch weiterlaeuft.

**Repraesentatives Foto.** Jeder Cluster zeigt ein Foto, berechnet bei der
Vorberechnung als Aggregat (Supercluster kennt map und reduce): das neueste
oder das mit der hoechsten Bewertung der Anwendung. Ein verschmolzener Cluster
zeigt so immer das Foto eines seiner Kinder; dessen Textur liegt beim
Verschmelzen schon bereit, und der Uebergang kann es morphen statt neu zu
laden.

**Darstellung wie in Fotos.** Abgerundetes Thumbnail mit weissem Rand und
Schatten, die Anzahl als Plakette oben rechts, ein einzelnes Foto ohne
Plakette. Die Thumbnails kommen ueber `ui.Picture` in der Vorschaugroesse der
Galerie und teilen sich deren Cache.

**Marker sind Views, gepoolt.** Die Anwendung baut den Inhalt eines Markers
(`func(maps.Point) gift.View`) wie eine `MKAnnotationView`. Die Karte bindet
Slots eines Pools um, statt zu mounten, und setzt die Positionen in ihrem
Layout, genau wie die Galerie ihre Kacheln (Abschnitt 10).

**Tippen.** Ein einzelnes Foto meldet `OnSelect(id)`. Ein Cluster zoomt
animiert auf die Stufe, auf der er zerfaellt (`getClusterExpansionZoom` bei
Supercluster), oder meldet `OnCluster(c)`, damit die Anwendung wie Fotos ein
Raster der enthaltenen Bilder zeigt; dafuer passt die Galerie ueber einer
Teilkollektion.

**POIs.** Derselbe Index; Marker als Nadel mit Symbol und Titel wie
`MKMarkerAnnotationView`. Titel ueberdecken sich nicht, der mit niedrigerer
Prioritaet weicht.

**GPS aus EXIF.** `asset` liest aus EXIF heute nur die Orientierung, im IFD0.
Neu: dem Zeiger auf das GPS-IFD (Tag 0x8825) folgen und Breite, Laenge und
Aufnahmezeit lesen, im selben Probe ohne zusaetzliche Ein- und Ausgabe;
`asset.Metadata` bekommt einen Ort. Koordinaten, die erst nach dem Probing
bekannt werden, kommen gebuendelt wie die Korrekturen der Galerie, und der
Punktindex wird dann versioniert neu aufgebaut. HEIC spaeter, siehe
Abschnitt 22.

### Nichts ausserhalb des Sichtbaren

Die Regel: kein Op, kein Request und kein Upload fuer etwas, dessen
Bildschirmgrenzen den Viewport nicht schneiden.

- Kacheln: exakter Schnitt mit dem Viewport-Polygon. Vorfahren als Ersatz
  werden auf ihren sichtbaren Teil geclippt.
- Marker und Beschriftungen: Indexabfrage, erweitert um die groesste
  Ausdehnung eines Markers, dann ein genauer Test mit den sichtbaren Grenzen
  des Markers einschliesslich Schatten und Plakette. Ein Marker, dessen
  Ankerpunkt draussen liegt, dessen Bild aber hineinragt, wird gezeichnet;
  einer knapp daneben nicht.
- Wetter: die Shader decken nur den Viewport ab. Partikel leben in einem
  Bereich relativ zum Viewport und werden neu gesetzt, wenn sie ihn verlassen.
- Pruefbar: ein `gifttest`-Helfer, der fuer jeden Op der Anzeigeliste prueft,
  dass seine transformierten Grenzen den Viewport schneiden, und Zaehler
  (`Map.Stats`: gezeichnete Kacheln, Marker, Abfragen) fuer Tests und
  `giftmetrics`.

### Wetter als parallaxe Ebenen

**Entschieden am 31.10.2026:** das Wettermodell ist wie die Karte hinter einer
Naht abstrahiert. DWD und GFS sollen beide moeglich sein; begonnen wird mit
dem genaueren DWD.

**Die Wetternaht.** Die Darstellung kennt keinen Anbieter, sondern normierte
Groessen auf einem regulaeren Lat/Lon-Gitter:

```go
package weather

// Provider liefert die Felder eines Wettermodells.
type Provider interface {
    Info() ProviderInfo
    // Fetch liefert die Felder des juengsten Laufs fuer Region, Zeitfenster
    // und Groessen.
    Fetch(ctx context.Context, q Query) (*Run, error)
}

type ProviderInfo struct {
    Name        string
    Coverage    geo.Rect      // ICON-D2: Deutschland und Nachbarn; GFS: die Welt
    Resolution  float64       // nominell, km
    Step        time.Duration // zeitlicher Abstand der Felder
    Horizon     time.Duration // Laenge der Vorhersage
    Cycle       time.Duration // Abstand der Modelllaeufe
    Variables   []Variable    // was der Anbieter liefert
    Attribution string
}

// Variable ist eine normierte Groesse: Bedeckung als Anteil von 0 bis 1,
// Niederschlag in mm/h, Wind in m/s, Temperatur in K.
type Variable uint8

const (
    CloudLow Variable = iota
    CloudMid
    CloudHigh
    PrecipRate
    PrecipKind // Regen, Schnee, Graupel
    Wind10m    // Vektor
    WindAloft  // Vektor in etwa 500 hPa; treibt die Wolken
    Temp2m
)
```

Jeder Anbieter schneidet sein Gitter auf die angefragte Region zu, rechnet es
bei Bedarf auf ein regulaeres Lat/Lon-Gitter um, normiert die Einheiten und
leitet selbst ab, was er nicht direkt liefert, etwa die Niederschlagsrate aus
aufsummiertem Niederschlag. Fehlt einem Anbieter eine Groesse, laesst die
Darstellung die Ebene weg, statt zu raten. Radar ist eine eigene, kleinere
Naht, `weather.Nowcast`: Niederschlag in Minutenschritten fuer die naechsten
ein bis zwei Stunden, wo es ihn gibt; danach uebernimmt das Modell.

|                         | DWD (zuerst)                              | GFS (danach)                                   |
|-------------------------|-------------------------------------------|------------------------------------------------|
| Modell                  | ICON-D2                                   | GFS                                            |
| Abdeckung, Aufloesung   | Deutschland und Nachbarn, 2,2 km          | weltweit, 0,25° (etwa 28 km)                   |
| Laeufe, Horizont        | alle 3 h, bis 48 h                        | alle 6 h, stuendlich bis 120 h                 |
| Wolken in drei Hoehen   | `clcl`, `clcm`, `clch`                    | `LCDC`, `MCDC`, `HCDC`                         |
| Niederschlag            | `tot_prec` (aufsummiert), `ww`            | `PRATE`, `CRAIN`, `CSNOW`                      |
| Wind                    | `u_10m`, `v_10m`; u, v in Druckflaechen   | `UGRD`, `VGRD` in 10 m und 500 mb              |
| Nowcast                 | Radar-Komposit RV, 5 min, 1 km            | keiner                                         |
| Bezug                   | opendata.dwd.de, GRIB2, bz2               | NOMADS-Filter nach Region und Groesse, GRIB2   |
| Nutzung                 | frei, auch kommerziell, mit Quellenangabe | gemeinfrei                                     |

Beide liefern GRIB2, also ein gemeinsamer Decoder in `weather`: regulaeres
Lat/Lon-Gitter (Vorlage 3.0), einfache Packung (5.0) und die komplexe Packung
mit raeumlicher Differenz, die GFS verwendet (5.3). Ob der DWD CCSDS packt
(5.42), was einen eigenen AEC-Decoder braeuchte, und welches Format das
tar-Archiv des Radars enthaelt, ist im ersten Wetterschritt zu pruefen.
Open-Meteo waere bequemer als beide, ist kommerziell aber nur mit Abo nutzbar,
und haengt bei Bedarf an derselben Naht.

**Felder.** `weather.Field` ist ein regulaeres Gitter mit Gueltigkeitszeit,
skalar (Bedeckung, Niederschlag) oder als Vektorfeld (Wind). Zwischen
Zeitschritten wird interpoliert, damit Vorhersage und Nowcast als Animation
abspielbar sind. Dekodiert wird ausserhalb der Frameschleife. Laeufe sind
unveraenderlich und werden auf der Platte gecacht; `weather.Sky` fragt nach
dem `Cycle` des Anbieters nach einem neuen. Auf die GPU kommen kleine
Datentexturen, etwa 512² RGBA8 mit tief, mittel, hoch und Niederschlag, eine
zweite fuer den Wind.

**Wolken.** Je Ebene ein Shader: die Bedeckung, bilinear aus dem Gitter des
Anbieters, moduliert ein fBm-Rauschen, das mit dem Hoehenwind treibt. Eine
weiche Schwelle macht daraus Dichte, die Lichtrichtung eine einfache
Schattierung. Gerechnet in halber oder viertel Aufloesung und weich
hochskaliert: Wolken sind weich, und die Fuellrate des V3D bei Full HD ist
knapp. Das Rauschen nutzt den Hash ohne Sinus aus 9a59e4f, damit Goldens auf
jeder GPU stimmen.

**Parallaxe.** Ueber der Karte steht eine gedachte Kamera in der Hoehe H. Eine
Ebene in der Hoehe h wird um H/(H−h) um die Viewportmitte skaliert und bleibt
an Weltkoordinaten verankert. Beim Verschieben laufen hohe Wolken schneller
als der Boden, beim Pinch wachsen sie staerker. Dazu Wolkenschatten: die
Dichte, versetzt um die Sonnenrichtung aus Zeit und Ort, dunkelt die Karte ab.
Der Versatz waechst mit der Hoehe der Ebene und ist der staerkste
Tiefenhinweis.

**Niederschlag.** Zwei Darstellungen, waehlbar. Die klassische Radarfarbskala
auf Bodenhoehe, informativ. Und eine atmosphaerische als prozeduraler Shader
ohne Zustand: Regenstriche oder Flocken, in Zellen gehasht, in einigen
Tiefen; Dichte nach Intensitaet, Neigung nach Wind, Schnee oder Regen nach
Niederschlagsart. Ohne Partikelzustand kostet das keine CPU.

**Wind.** Stroemungslinien wie bei earth.nullschool oder Windy: einige
tausend Partikel, auf der CPU durch das Vektorfeld bewegt (RK2, unter
0,1 ms), als verblassende Spuren gezeichnet. Dafuer fehlen dem Render-Vertrag
zwei Dinge: ein Op fuer Dreiecke oder Liniensegmente und ein ueber Frames
bestehendes Offscreen-Ziel fuer die Spuren; der Layer-Cache ist ein Cache und
kein Zustand. Der Dreiecks-Op ist dieselbe Erweiterung, die die Alternative
fuer Vektorkacheln braucht und spaeter Routen und Flaechen als Overlays. Er
lohnt sich einmal fuer alle.

**Qualitaetsstufen** wie bei Glass (Abschnitt 8): Aus; Reduziert mit
statischen Wolken ohne Rauschanimation in viertel Aufloesung, Radarfarben und
ohne Partikel; Voll; Adaptiv nach Messung. Animiertes Wetter haelt die
Frameschleife am Laufen. Ruht die Karte, laeuft das Wetter mit 30 statt
60 fps, ueber `Animate` mit Intervall wie die Bildschirmtastatur.

### API-Skizze

```go
tiles, err := maps.PMTiles(filepath.Join(cache, "gift/maps/oldenburg.pmtiles"))
if err != nil { ... }
m := maps.New(maps.Config{
    Tiles: tiles,               // oder maps.PMTilesURL, maps.XYZ, ...
    Style: maps.ProtomapsStyle, // passend zum Schema der Kacheln
})
m.SetCamera(maps.Camera{Center: geo.LatLon(53.14, 8.21), Zoom: 12}, false)

photos := maps.NewPoints(maps.Photos(collection), maps.Clustering{Radius: 60})
sky := weather.NewSky(dwd.ICOND2(), dwd.Radar()) // spaeter auch gfs.Global()

return maps.View(m).
    Points(photos, maps.PhotoMarker).
    OnSelect(func(id maps.ID) { /* Foto oeffnen */ }).
    OnCluster(func(c maps.Cluster) { /* Raster zeigen oder hineinzoomen */ }).
    Weather(sky). // *weather.Sky
    Key("map")
```

| MapKit                                        | gift                                        |
|-----------------------------------------------|---------------------------------------------|
| `MKMapView`                                   | `maps.View` ueber `*maps.Map`               |
| `MKMapCamera`                                 | `maps.Camera`                               |
| `MKCoordinateRegion`                          | `geo.Region`                                |
| `MKAnnotation`                                | `maps.Point`                                |
| `MKAnnotationView`, `MKMarkerAnnotationView`  | Marker-Funktion, `maps.Marker`, `maps.PhotoMarker` |
| `MKClusterAnnotation`                         | `maps.Cluster`                              |
| `MKTileOverlay`                               | `maps.Provider`                             |
| `mapView(_:regionDidChangeAnimated:)`         | `OnCameraChange`, am Ende einer Geste       |

Pakete: `geo` (Koordinaten, Projektion, Region; ohne UI, wie `geom`),
`ui/maps` (Karte, Kartennaht, Kacheln, Stil, Punkte, Marker), `weather`
(Wetternaht, Felder, GRIB2, Darstellung) mit je einem Unterpaket pro Anbieter,
`weather/dwd` und spaeter `weather/gfs`, damit die Anbieter austauschbar
bleiben und eine Anwendung nur importiert, was sie nutzt. Dazu in `asset` der
Ort in `Metadata` und der Standard-User-Agent, im Render-Vertrag spaeter der
Dreiecks-Op und das bestehende Offscreen-Ziel.

### Schritte

| Schritt | Inhalt                                                                                         | Abnahme |
|---------|------------------------------------------------------------------------------------------------|---------|
| M1      | `geo`, Kamera, Gesten, sichtbare Menge, Ersatzkacheln, Budgets; die Kartennaht `maps.Provider` mit `maps.DebugTiles` | Anker bleibt unter dem Pinch; nichts ausserhalb (Helfer); Golden gedreht bei Zoom 3,4 ohne Naht; Pi 5, Full HD: Verschieben, Pinch, Drehen mit p95 ≤ 17,5 ms |
| M2      | Selbst gehostete Vektorkarte: `maps.PMTiles`, `maps.PMTilesURL`, MVT, Raster-Decode-Stufe, Protomaps-Stil hell und dunkel, Live-Beschriftungen, Namensnennung; Standard-User-Agent in `asset.HTTP` | Oldenburg offline auf dem Pi und per Range von einem lokalen Server; Rasterzeit der dichtesten Kachel gemessen und Entscheidung Rastern oder Dreiecke; Verschieben und Pinch mit p95 ≤ 17,5 ms |
| M3      | Punktindex, Clustering, gepoolte Marker, Uebergaenge, Fotomarker, GPS aus EXIF, Tippen          | 100 000 Fotos: Vorberechnung auf dem Pi im Hintergrund unter 0,5 s, Abfrage unter 50 µs ohne Allokation; Pinch ueber alle Stufen mit Thumbnails, p95 ≤ 17,5 ms |
| M4      | Zweiter Kartenanbieter als Beweis der Naht: `maps.XYZ` fuer Raster, Pruefung des Stils gegen das Schema, kein Prefetch fuer die OSMF | Wechsel zwischen PMTiles und XYZ allein ueber die Konfiguration; Handtest gegen OSM; ein zweiter Besuch laedt nichts neu |
| M5      | Wetter mit dem DWD: Wetternaht, GRIB2, ICON-D2, Radar RV, Wolken mit Schatten, Niederschlag, Wind mit Dreiecks-Op, Parallaxe, Stufen | Pi 5, Full HD, Stufe Reduziert mit p95 ≤ 17,5 ms; Stufe Voll gemessen |
| M6      | GFS als zweiter Wetteranbieter; ausserhalb der Abdeckung des DWD uebernimmt GFS (`weather.Combine`) | dieselbe Szene mit beiden Anbietern; kein Sprung am Rand der Abdeckung |
| M7      | Kitchen-Sink-Demo, Doku-Seiten                                                                 | — |

Die selbst gehostete Vektorkarte (M2) kommt direkt nach dem Fundament, weil
sie die entschiedene Quelle ist; danach die Fotos (M3) als Haupteinsatz. Der
zweite Kartenanbieter (M4) beweist die Naht, bevor sich zu viel auf PMTiles
eingeschliffen hat. Das Wetter zuletzt, weil es den Dreiecks-Op braucht, und
dort derselbe Beweis mit GFS als zweitem Anbieter (M6).

### Entscheidungen

Am 31.10.2026 entschieden:

1. Die Kartenquelle ist abstrahiert (die Kartennaht), der Anbieter wechselbar.
   Begonnen wird mit einem selbst gehosteten PMTiles-Ausschnitt von Oldenburg.
2. Das Wettermodell ist abstrahiert (die Wetternaht), DWD und GFS sind beide
   vorgesehen. Begonnen wird mit dem genaueren DWD.

Damit erledigt:

3. Drehen: Vektorkacheln mit Live-Beschriftung kommen in M2, vor jeder
   Rasterquelle; die Schrift bleibt bei jeder Drehung aufrecht. Ein
   Rasteranbieter (M4) dreht seine eingebackene Schrift mit; fuer ihn kann die
   Karte das Drehen abschalten, weil `ProviderInfo` die Kachelart nennt.

Weiter gilt:

4. Neigung, also echtes 3D, bleibt draussen; die sichtbare Menge ist dafuer
   vorbereitet.

Offen, aber erst fuer den Einsatz zu klaeren: ob der Ausschnitt im Produkt
auf dem Geraet liegt (Datei) oder auf einem eigenen Server (Range). Die Naht
kann beides.

### Risiken

- Das Rastern dichter Vektorkacheln ist auf dem Pi zu langsam; dann der
  Dreiecks-Op, der fuer den Wind ohnehin kommt.
- Die Fuellrate der Wolken auf dem V3D; dann Aufloesung und Stufen.
- GPU-Speicher: Kacheln, Thumbnails und Wetter teilen ihn und brauchen ein
  gemeinsames Budget.
- GRIB2: einfache (5.0) und komplexe Packung (5.3) sind sicher noetig, ob der
  DWD CCSDS (5.42) verwendet, ist ungeprueft, ebenso das Radarformat.
- Vektorschemata: ein Wechsel zu einem Anbieter mit anderem Schema braucht
  einen eigenen Stil. Das ist gewollt und in der Naht sichtbar, kostet aber
  Arbeit je Anbieter.
- Die taeglichen Protomaps-Builds verschwinden nach einiger Zeit. Ein
  geschnittener Ausschnitt gehoert auf eigenen Speicher, nie als Verweis auf
  `build.protomaps.com` in eine Konfiguration.
- Lizenzpflichten: ODbL-Namensnennung, Quellenangabe des DWD, Lizenz des
  Protomaps-Stils pruefen.

### Umsetzung und Messungen

Gebaut wie geplant, mit diesen Abweichungen und Ergaenzungen:

- **Pakete.** `geo`, `ui/maps`, `weather`, `weather/grib2`, `weather/dwd`,
  `weather/gfs`; im Render-Vertrag `render.ImageTile`, `OpTriangles` mit der
  Vertex-Seitentabelle; in `asset` `DefaultUserAgent`, `Pipeline.Post` und
  `ReadExif`; in `ui` `MeasureText`, `DrawText`, `Picture.DrawTile` und
  `Picture.DrawFit`; `gesture.WheelValue.Precise`;
  `PaintContext.AppendVertex`. Beispiel `cmd/example-maps`, Demo `map` der
  Kitchen Sink, Doku-Seiten "Map" und "Maps and Weather".
- **Naehte zwischen Kacheln.** Bei gebrochenem Zoom und Drehung zeigten die
  Kanten der Kacheln den Hintergrund: lineare Filterung mischt den Randtexel
  mit dem transparenten Rand der Textur. `render.ImageTile` tastet nur
  zwischen den Mittelpunkten der Randtexel ab; der GPU-Test bei Zoom 3,4 und
  17 Grad zaehlte vorher 1364 Fugenpixel, jetzt keines.
- **Vektorkacheln bleiben auf der CPU.** Die dichteste Kachel Oldenburgs
  (z15, 4816 Objekte) brauchte auf dem Pi 5 bei 256 Pixeln 23,6 ms; das
  Rastern in eine Alpha-Maske und Zusammensetzen nur der bedeckten Pixel
  brachte 11,1 ms, unter den 15 ms der Entscheidung. Der Dreiecks-Op war
  dafuer nicht noetig.
- **Beschriftungen** werden in einer eigenen Goroutine aus denselben
  Kacheln gelesen und ueber `asset.Pipeline.Post` uebergeben, weil ein Bild
  aus dem Cache kommen kann, ohne dass gezeichnet wird. Ein Frame shapt
  hoechstens zwoelf neue Namen; ein Schwenk in eine Strasse voller neuer
  Namen kostete vorher 14 ms Update, jetzt 1,2 ms.
- **Marker** sind keine gepoolten Views, sondern werden von der Karte selbst
  gezeichnet und im eigenen Tap-Erkenner getroffen; das spart den Build beim
  Schwenken. Sie werden in Ebenen ohne Ueberlappung Teil fuer Teil gezeichnet,
  was die Draw-Calls einer Fotokarte halbierte. Der Clusterradius ist 80 pt
  statt 60: bei 56 pt grossen Markern liessen 60 sie ueberlappen.
- **Gesten auf einem Kind.** Ein Knoten hat einen Timer, und der der Karte
  (naechstes Frame, Wiederholung, Einblenden) ersetzte den, mit dem ein Tap
  einen Doppeltipp ausschliesst. Gesten und Tasten liegen deshalb auf einer
  Eingabeflaeche ueber der Karte.
- **Wetter ohne neuen Shader.** Wolken, Schatten und Radar werden in einer
  Goroutine in Texturen gerechnet, wenn Lauf, Zoom oder Region wechseln, und
  nur, wenn die Karte ruht; im Frame sind sie Bilder mit Drift und
  Parallaxe. Wind und Niederschlag sind Partikel als `OpTriangles`; ein
  ueber Frames bestehendes Offscreen-Ziel war nicht noetig. Das Radar liegt
  ueber den Wolken, weil es unter einer geschlossenen Decke sonst
  verschwindet.
- **GRIB2.** DWD wie NOMADS-Filter liefern einfache Packung (5.0) mit
  Bitmap, beide am 31.10.2026 geprueft; 5.3 und CCSDS waren nicht noetig.
- **Zwei Fehler im Backend** zeigten sich an der Karte und betrafen jede
  Ansicht: Unter `DirectToScreen` vergass `BeginFrame` die beim Malen
  aufgeschobenen Uploads, und ein Bild, das auf ein Band wartete, galt als
  abgelehnt statt als aufgeschoben. Beide liessen eine Ansicht, die nur bei
  Bedarf zeichnet, mit fehlenden Bildern stehen. Behoben in 2ed5a14.
- **Flackern beim Zoomen und Verschieben** auf dem Mac (Dichte 2), Bild fuer
  Bild mit dem `capture` der Automatisierung gefunden; drei Ursachen:
  - Bereit hiess dekodiert, nicht hochgeladen. Nach einem Zoom fielen die
    Ersatzkacheln weg, sobald die neuen dekodiert waren, und die Karte war
    leer, bis das Upload-Budget sie Frame fuer Frame nachgeliefert hatte.
    Jetzt bleibt der Ersatz liegen, bis die Kachel einmal gezeichnet ist,
    und bevorzugt wird Ersatz, dessen Textur schon da ist. Das Beispiel
    laedt zwei Kacheln je Frame: 512 KiB unter Linux, sonst 2 MiB.
  - Die Schriftgroesse der Beschriftungen folgte dem Zoom stufenlos; jede
    neue Groesse wurde neu vermessen (zwoelf je Frame) und neu gerastert.
    Waehrend eines Zooms verschwanden fast alle Beschriftungen und blendeten
    danach wieder ein. Jetzt einmal vermessen und skaliert, in halben
    Punkten gestuft; Beschriftungen noch nicht gelesener Kacheln ersetzen
    die der Eltern- oder Kindkacheln, und eine kurz verdraengte
    Beschriftung blendet nicht neu ein. Fehlgriffe im Glyphenatlas der
    Pi-Messfolge: rund 410 statt rund 1000.
  - Eine neue Wetterberechnung verwarf die alte Textur vor dem Upload der
    neuen. Jetzt bleibt die alte bis dahin; beim Verschieben wird
    nachgerechnet, sobald die Ansicht dem Rand naeher kommt als ein
    Viertel ihrer Groesse, und die Raender laufen weich aus.
  Auf dem Pi unveraendert innerhalb der Streuung (Vektorkarte p95 17,4 ms
  wie vorher).
- **Schwarze Frames auf dem Mac**, das Flackern des ganzen Bildschirms, das
  danach blieb: Das `capture` zeichnet ueber den Offscreen und konnte es nie
  zeigen; eine Bildschirmaufnahme mit 60 Bildern je Sekunde zeigte Frames, in
  denen nur die Beschriftungen auf Schwarz standen. Ebitengines Metal-Treiber
  beginnt jeden Render-Pass auf den Bildschirm mit einem Loeschen, und ein
  Frame hat mehrere, sobald mitten darin etwas anderes geschrieben wird: eine
  Kachel hochgeladen, eine Glyphe in den Atlas gelegt. `DirectToScreen`
  zeichnet deshalb nur noch unter OpenGL direkt, sonst ueber den Offscreen.
  Danach in 540 aufgenommenen Frames keiner mehr dunkel; auf dem Pi (OpenGL
  ES, weiter direkt) unter 80 Bildschirmfotos waehrend acht Wuerfen keiner.
- **Kacheln, die nie kamen**: grau beim Herauszoomen, unscharf beim
  Hineinzoomen. Ein angekommenes Bild galt im Bilddienst fuer immer als
  bereit und wurde nie wieder angefordert, auch wenn seine Textur verdraengt
  war und seine Pixel aus dem CPU-Cache ebenfalls, oder die Pixel verdraengt
  wurden, bevor das Upload-Budget sie hochgeladen hatte. Nachgestellt: auf
  Stufe 11, dann auf 15 zwoelf Wuerfe, zurueck auf 11, und die Karte blieb
  grau. Jetzt verliert ein solches Bild den Zustand bereit, und das naechste
  Layout fordert es neu an. Nebenbei: Ein bereites Bild sammelte bei jedem
  Layout den Invalidator des Anfragenden, ohne dass ihn je jemand leerte.
  Das Beispiel gibt dem CPU-Cache ausserhalb von Linux 256 MiB statt 64,
  weil eine Kachel bei Dichte 2 1 MiB gross ist.
- **Ruckeln**: Ein Wurf von 2,2 s bekam auf dem Mac 141 Bildwechsel, davon 14
  ohne Update, die das Bild davor noch einmal zeigten, und 8 mit zweien; auf
  dem Pi 11 ohne und 10 mit zweien. Die Bildwechsel kamen puenktlich, aber
  Ebitengine zaehlt die Ticks eines Bildwechsels gegen die Uhr und rundet,
  und sechzig Bildwechsel zu sechzig Ticks liegen genau auf der Grenze.
  Ohne gesetzte `TPS` laeuft das Backend jetzt ein Update je Bildwechsel
  (`SyncWithFPS`); die Zeit von gift ist die Wanduhr und nicht der Tick, im
  Leerlauf gilt `IdleTPS` wie bisher. Danach auf beiden Geraeten jeder
  Bildwechsel eines Wurfs mit genau einem Update gezeichnet.
- **Beschriftungen am Rand** verschwanden, sobald ihr Kasten den Kartenrand
  beruehrte, und Kandidaten kamen nur aus Kacheln im Bild. Jetzt verlassen sie
  die Karte ueber den Rand, angeschnitten wie die Karte darunter, und die
  Kandidaten kommen aus allen Kacheln, die das um `labelReach` vergroesserte
  Sichtfeld schneidet.
- **Jenseits eines regionalen Archivs**: Ein PMTiles-Ausschnitt haelt auf jeder
  Stufe die ganzen Kacheln, die seine Region beruehren; eine grobe Stufe zeigt
  deshalb weiter ueber den Rand hinaus als eine feine. Die Karte fragte
  Kacheln ausserhalb nicht an, und beim Hineinzoomen verschwand, was die
  groebere Stufe gezeigt hatte, etwa das Zwischenahner Meer westlich von
  Oldenburg. Jetzt wird eine Kachel ausserhalb aus der Geometrie ihres
  naechsten Vorfahren innerhalb gezeichnet, wie oberhalb der letzten Stufe,
  bis zur Kachel der Stufe 0, die die ganze Erde zeigt; eine Rasterkachel
  steht dort vergroessert ein. Eine Reichweite von vier Stufen verschob die
  Grenze nur: Spanien teilt mit Oldenburg nur die Kachel der Stufe 0 und war
  auf Stufe 4 da, auf 5 nicht. Begrenzt ist der Ueberzoom auf vierzehn
  Stufen, bis wohin der Rasterer mit float32 auf einen halben Pixel genau
  zeichnet.

Raspberry Pi 5, Vollbild 1920 x 1080, Gestenfolge ueber die
Automatisierung (vier Wuerfe, sechs Raststufen des Mausrads), Kiosk-
Einstellungen, zwei Worker, Upload-Budget zwei Kacheln je Frame:

| Szene                                              | Frame-Intervall p95 |
|----------------------------------------------------|---------------------|
| Vektorkarte Oldenburg, Zoom 14,5, um 30 Grad gedreht | 17,4 ms           |
| dieselbe, Zoom 15,5 (ueber die letzte Stufe hinaus) | 17,4 ms            |
| 2000 Fotos, Zoom 13                                 | 17,4 ms            |
| 2000 Fotos, Zoom 15, gedreht                        | 18,9 ms            |
| Wetter des DWD, nur Wind                            | 17,3 ms            |
| Wetter des DWD, geschlossene tiefe Wolkendecke      | 19 bis 21 ms       |

Index von 100 000 Fotos: 264 ms im Hintergrund, Abfrage eines Full-HD-
Ausschnitts 3,6 Mikrosekunden ohne Allokation. In einem Fenster statt im
Vollbild schafft der Pi bei 1920 x 1080 keine 60 Hz, gleich mit welchem
Inhalt: der Compositor setzt das Fenster zusammen.

### Offen

- Das Wetter unter geschlossener Bewoelkung haelt die 17,5 ms nicht; ohne
  neues Vorrechnen erreicht es beim Festhalten 58 Bilder je Sekunde, und
  woher die Spitzen der Messfolge kommen, ist nicht geklaert.
- Fotos bei Zoom 15 gedreht: 104 Bild-Draw-Calls je Frame. Ein Texturatlas
  fuer gleich grosse kleine Bilder, Kacheln wie Vorschaubilder, ist der
  Kandidat.
- Radar-Nowcast des DWD (RV, polarstereographisches RADOLAN-Gitter) ist
  nicht gebaut; der Niederschlag kommt aus dem Modell.
- Nicht gebaut: Zoom-Schwung nach einem Pinch, Zwei-Finger-Tipp zum
  Herauszoomen, gebogene Strassennamen, Symbole fuer POIs, Clustering ueber
  den Antimeridian, Neigung.

### Quellen

- OSMF Tile Usage Policy: https://operations.osmfoundation.org/policies/tiles/
- OSM-Namensnennung: https://osmfoundation.org/wiki/Licence/Attribution_Guidelines
- PMTiles v3: https://github.com/protomaps/PMTiles/blob/main/spec/v3/spec.md
- Protomaps-Builds: https://docs.protomaps.com/basemaps/downloads
- PMTiles-Werkzeug: https://github.com/protomaps/go-pmtiles
- Mapbox Vector Tile: https://github.com/mapbox/vector-tile-spec
- Supercluster: https://github.com/mapbox/supercluster, KDBush: https://github.com/mourner/kdbush
- J. J. van Wijk, W. A. A. Nuij: Smooth and efficient zooming and panning, InfoVis 2003
- DWD Open Data: https://opendata.dwd.de/, Nutzungsbedingungen: https://www.dwd.de/copyright
- GFS ueber NOMADS: https://nomads.ncep.noaa.gov/
- Hash ohne Sinus: https://www.shadertoy.com/view/4djSRW

## 38. Trackpad-Momentum unter macOS

Gemeldet (01.11.2026): mit Schwung gescrollt schiesst besonders die Liste weit
ueber das Ende hinaus und bleibt dort viel zu lange.

- Ursache: Ebitengines Cocoa-Port liest wie GLFW nur `scrollingDeltaX/Y`,
  nimmt praezise Deltas mal 0,1 und verwirft `phase`, `momentumPhase` und
  jedes Event ohne Delta, also auch das Abheben. Das Momentum, das macOS nach
  dem Abheben schickt, kam bei gift als Finger an, der noch eine Sekunde
  weiterzieht: `wheelBounce` dehnte damit wie unter einem Finger. Gemessen im
  Kitchensink (Viewport 676 pt): bis 280 pt ueber den Anfang gezogen, rund
  1,3 s gehalten, Rueckfeder erst 120 ms nach dem letzten Momentum-Delta. Ein
  eigener Fling lief nicht zusaetzlich; ein praezises Rad stoppt ihn.
- Entscheidung: das Backend liest die Phasen selbst, mit einem lokalen
  NSEvent-Monitor (purego/objc, in `Run` auf dem Hauptthread installiert), und
  nimmt Delta und Phase aus demselben Event; `eb.Wheel` bleibt Rueckfall,
  solange der Monitor nichts gesehen hat. Neu: `App.PointerWheelPhase`,
  `WheelPhase` (Contact, Lift, Momentum) und `Event.Phase`.
- Physik wie AppKit, das WebKit im `ScrollingEffectsController` nachbaut:
  Finger dehnen mit (1 − 1/(x·0,55/d + 1))·d und halten die Dehnung bis zum
  Abheben; das Abheben federt sofort zurueck und verwirft das folgende
  Momentum; Momentum, das an ein Ende stoesst, prallt mit seiner
  Geschwindigkeit ab, x(t) = (x0 + 0,31·v·t)·e^(−12,5·t), und der Rest wird
  geschluckt, auch nicht an einen aeusseren Container weitergereicht.
- Lokal gegen AppKit (macOS 27.2) per `dlsym` nachgemessen:
  `_NSElasticDeltaForTimeDelta` ist genau (x0 − 0,31·v·t)·e^(−12,5·t), mit
  umgekehrtem Vorzeichen der Geschwindigkeit, und
  `_NSHyperbolicElasticDeltaForReboundDelta(x, c, d)` genau gifts `rubber`.
  Ergebnis am Bildschirm: 26 pt Ausschlag bei rund 3000 pt/s, nach etwa
  0,45 s zurueck.
- Unveraendert: ohne Phasen (Linux, Pi, Windows) dehnt ein Trackpad weiter,
  bis die Deltas aufhoeren; Touch federt weiter mit ω = 14.
- Offen: Praezisions-Touchpads unter Windows liefern ebenfalls Traegheit ohne
  Phasen. Systemweit gepostete Events (`CGEventPost`) brauchen das Recht der
  Bedienungshilfen; geprueft wurde mit `postEvent:` in den eigenen Prozess.
- Quellen: WebKit `ScrollingEffectsController.mm`, `NSScrollViewSPI.h` und
  der alte `ScrollElasticityController.mm`; Chromium
  `elastic_overscroll_controller_exponential.cc`; Apple-Doku zu
  `NSEvent.phase` und `momentumPhase`; GLFW-Issue 1429.
- Nachgezogen (04.11.2026): Ebiten v2.10.1 -> v2.10.5. Auf einem M1-MacBook
  stuerzte die Kitchensink beim Start mit einem Stapelueberlauf ab:
  `updateTrackingAreas` der GLFW-Content-View ruft super ueber puregos
  `SendSuper`, das von der Laufzeitklasse aus sucht; macht KVO die View zu
  einer Unterklasse (dort vermutlich die Touch Bar oder ein Helfer im
  Prozess), findet super dieselbe Methode wieder. v2.10.5 ruft super relativ
  zur definierenden Klasse. Mit einem KVO-Beobachter auf der View nachgestellt:
  v2.10.1 stuerzt ab, v2.10.5 nicht.

## 39. Listen: Auswahl, Hover und Trennstriche

Gemeldet (01.11.2026): die Liste der Hauptnavigation im Kitchensink sieht mit
Hover, Auswahl und Trennstrichen zusammen nicht harmonisch aus.

- Befund: die Navigation ist `ui.List` aus `ui.Row` und `ui.Section` in einem
  `ui.VScroll`. Der Hover war eine randvolle, eckige Flaeche in
  `ColorControlHover` (hell 244/246/250 auf Weiss, kaum zu sehen; dunkel ein
  kraeftiges Blaugrau), die Auswahl eine VStack-Huelle im Kitchensink mit 14 %
  Akzentfarbe und Radius 8, und die Trennstriche liefen an beiden entlang.
- Original gemessen, SwiftUI `List` mit `.sidebar` unter macOS 27.2, aktives
  Fenster: keine Trennstriche; Auswahl neutral grau (hell 228 → 206, dunkel
  73 → 99), 10 pt Einzug je Seite, volle Zeilenhoehe, Radius etwa 6 pt; Label
  fett, Symbole in Akzentfarbe; kein Hover. Recherche: UIKit blendet die
  Trennstriche um eine hervorgehobene Zelle aus; iPadOS-Sidebars haben keine;
  macOS-`.inset`-Tabellen runden die Auswahl und ruecken die Trennstriche auf
  die Textkante ein.
- Entscheidung: `RowView.Selected`; Hover, Druck und Auswahl sind eine Form,
  gerundet mit `RowCornerRadius` (8 bei 44-pt-Zeilen), neutral als Label-Farbe
  mit Alpha (hell 5/10/16 %, dunkel 7/14/20 %), die Auswahl bleibt unter dem
  Zeiger. `ListView` zeichnet keinen Trennstrich neben einer Zeile mit Flaeche
  (`PaintContext.ChildInteraction`); der Platz bleibt. `Separators(false)`
  nimmt sie samt Platz weg. Die Kitchensink-Sidebar zeichnet keine sichtbaren
  Trennstriche, behaelt aber ihren Punkt Fuge, damit Hover und Auswahl
  nebeneinander nicht verschmelzen; als Wurzel eines Navigationsstapels bleibt
  sie eine Liste mit Trennstrichen.
- Nicht uebernommen: das fette Label der Auswahl (die Standardschrift hat
  keinen familienunabhaengigen fetten Schnitt) und Symbole in Akzentfarbe.
- Nachgezogen: `VirtualList` hat dieselben Flaechen (`rowFaces`,
  `RowCornerRadius`). Eine Zeile zeichnet ihren Strich unten selbst; ob die
  naechste Zeile eine Flaeche hat, sammelt die Liste vor dem Malen der Zeilen
  per `ChildInteraction` je Slot ein (`ListState.lit`), weil die Slot-Reihenfolge
  nicht die Reihenfolge der Eintraege ist. Die Flaeche laesst den Punkt des
  Strichs frei, so bleibt zwischen zwei Flaechen eine Fuge wie in `ListView`.

## 40. Typst als Seiten-Engine (Durchstich)

Anlass (01.11.2026): Recherche zu PDF, Richtext und Typst (Bericht unter
`reports/`, nicht versioniert); gewuenscht war ein Durchstich mit Typst als
cgo-freie Shared Library.

- Aufbau: `typst/ffi` ist ein Rust-Crate (Typst 0.15.1, gepinnt) mit C-ABI,
  gebaut als `libgifttypst`; `typst` laedt sie wie libturbojpeg per purego,
  gift baut weiter mit `CGO_ENABLED=0`. Hinein gehen Schriftdateien und der
  Quelltext, heraus pro Seite eine flache Display-Liste in Punkt
  (Glyphenlaeufe, Rechtecke, Dreiecke, Bildflaechen) und auf Wunsch das PDF.
  Die Engine behaelt `World` und Quelltext, Typsts Memoisierung macht das
  Neusetzen inkrementell.
- Gezeichnet wird mit gifts eigenem Renderer (`ui/typstview`): Typsts Glyphen
  laufen durch gifts Glyphen-Atlas, weil `AddFont` dieselben Bytes auch in
  `internal/text` laedt; Glyphenursprung und duenne Linien werden auf ganze
  Geraetepixel gerastet, damit Tabellenlinien gleich stark bleiben.
- Jede Glyphe traegt den Byte-Offset ihres Textes im Quelltext (-1 fuer
  Erzeugtes wie Seitenzahlen). Daraus: Klick auf die Seite → Offset, Offset →
  Cursor. `cmd/example-typst` editiert damit direkt auf der gesetzten Seite;
  getippte Zeichen werden fuer Markup maskiert (`#` → `\#`), Enter erzeugt
  einen neuen Absatz.
- Gemessen (Apple M5, ein Zeichen in der Mitte, Neusetzen samt Uebergabe
  aller Seiten an Go): 1 Seite 0,08 ms, 5 Seiten 0,5 ms, 45 Seiten 6,3 ms,
  134 Seiten 34 ms. Die Bibliothek ist 34 MB gross (gestrippt).
- Nicht im Durchstich: Bilder, Dateien und Pakete fuer Typst, Verlaeufe,
  Clips, gedrehter Text, nicht-konvexe Fuellungen, nur geaenderte Seiten
  uebergeben, IME, Auswahl, Undo, Bedienungshilfen, Bidi beim Cursor.
- Gemessen auf dem Raspberry Pi 500 (BCM2712 wie der Pi 5, Trixie): Typst
  verlangt Rust 1.92, Trixie bringt 1.85, gebaut wurde deshalb mit Rust 1.99
  per rustup. Der Build dauert dort gut 7 Minuten, die Bibliothek ist 36 MB
  gross, alle Tests laufen. Ein Zeichen in der Mitte kostet bei 1 Seite
  0,2 ms, 5 Seiten 1,4 ms, 45 Seiten 20 ms, 134 Seiten rund 100 ms, das Drei-
  bis Vierfache des M5. Bei 45 und 134 Seiten liegen rund 70 % der Zeit in
  Rust (Typst samt Kodieren aller Seiten) und knapp 20 % im Dekodieren aller
  Seiten in Go; nur geaenderte Seiten zu uebergeben spart also hoechstens
  ein Viertel, der Rest ist Typsts Neusetzen.
- Das Beispiel auf dem Pi 500 (Fenster 1280 x 860 unter labwc, 3 Seiten mit
  zwei Tabellen, 48 Zeichen im Abstand von 110 ms auf der Seite getippt):
  Neusetzen p50 7,1 ms, p95 9,0 ms, einmal 48 ms; Frame-Intervall p50
  16,7 ms, p95 17,2 ms, p99 18,3 ms, ein Frame verpasst; Draw-CPU p95
  2,0 ms. Bereit 0,26 s nach dem Start, das erste Setzen 42 ms.
- Eingebettet (01.11.2026): `typst/embedded` traegt die Bibliothek fuer
  macOS arm64 und Linux amd64 und arm64, gzip-komprimiert (13,6, 14,1 und
  14,8 MB, zusammen 42,5 MB im Repository und in jedem Modul-Download).
  Wer sie will, importiert das Paket fuer den Seiteneffekt; eingebettet wird
  nur die Bibliothek der Zielplattform (das Beispiel waechst von 24 auf
  38 MB), ohne den Import zahlt eine Anwendung nichts. Beim ersten Gebrauch
  wird sie nach `os.UserCacheDir()/gift/typst/<Pruefsumme>/` entpackt
  (M5 0,17 s, Pi 500 0,4 s), danach nur noch geladen. Reihenfolge der
  Suche: `Open(path)`, `GIFT_TYPST_LIB`, eingebettet, neben dem Programm,
  Suchpfad des Linkers.
- `typst/ffi/build.sh` baut alle drei mit der in `rust-toolchain.toml`
  gepinnten Toolchain (Rust 1.99.1 per rustup), Linux per cargo-zigbuild
  gegen glibc 2.28 (Debian 10, Ubuntu 20.04, RHEL 8 und spaeter); auf dem
  M5 dauert das gut 4 Minuten. Die Linux-Bibliotheken haengen nur an libc,
  libm, libpthread und libdl. Cross- und nativ gebaute Bibliothek sind auf
  dem Pi 500 gleich schnell (45 Seiten je 20 ms). Gzip statt zstd (10,5 MB)
  oder xz (9,3 MB), weil beide eine neue Abhaengigkeit braeuchten.
- Geprueft auf macOS arm64 und dem Pi 500 (Tests und Beispiel) und in
  Docker: Debian 10 (glibc 2.28) auf amd64 und arm64, Ubuntu 26.04
  (glibc 2.43) auf amd64, jeweils alle Tests von `typst` und
  `typst/embedded`; amd64 lief dabei unter Rosetta.
- Offen: iOS braucht einen eigenen Weg
  (Framework im App-Bundle oder statisch gelinkt); signierte macOS-Apps mit
  Hardened Runtime muessen die Bibliothek signiert im Bundle mitbringen.

## 41. Typst-Dokumente auf der Seite editieren, Code-Editor

Anlass (01.11.2026): gewuenscht waren eine einfach zu benutzende Richtext-
Komponente zum Editieren und Anzeigen, die ganz auf Typst als Format beruht,
die PDF-Erzeugung in der Kitchen Sink und ein Code-Editor mit Zeilennummern und
Syntaxfarben, den das Typst-Beispiel nutzt und der Fehlerzeilen rot markiert.

- `ui.CodeEditor` ist ein `TextArea` ueber demselben `TextEditor`; der Knoten
  des Areas bekommt einen optionalen `codeState` (Gutter in der linken
  Polsterung, Farben je Token, Marken), so dass Auswahl, Scrollen und Eingabe
  dieselben bleiben. `ui.Highlighter` liefert `ui.Token`s von zwoelf Arten,
  Farben nach Xcode hell und dunkel. `CodeMark` (Byte-Bereich) toent die
  beruehrten Zeilen, unterstreicht den Text und faerbt die Zeilennummer.
  Tab rueckt ein (Zeile oder Auswahl), Shift-Tab aus, Enter behaelt die
  Einrueckung, Escape und dann Tab verlaesst den Editor. Keine Tabstopps: ein
  Tab ist ein Zeichen breit und wird leer gezeichnet (der Shaper haette ein
  Kaestchen).
- `ui/syntax` (eigenes Paket, damit `ui` keinen Lexer traegt): `syntax.Typst`
  (ein Durchlauf mit Modus-Stapel fuer Markup, Code und Mathe; 10 KB in
  24 Mikrosekunden ohne Allokation) und `syntax.Go` (go/scanner). Gefuzzt.
- `ui/typstview`: `Document` haelt Quelltext, Caret und Auswahl und setzt auf
  einer eigenen Goroutine; Ergebnisse kommen ueber ein `gift.Token` der
  beobachtenden Komponente zurueck (`Watch`). `Editor` (Werkzeugleiste und
  editierbare Seiten) und `Viewer`. Jede Bearbeitung auf der Seite ist eine
  Bearbeitung des Quelltexts: getippte Markup-Zeichen werden maskiert (in
  Strings anders als im Markup), Loeschen entfernt nur Gezeigtes und laesst
  Markup stehen, Fett/Kursiv mit `*`/`_` an Wortgrenzen und `#strong[]`/
  `#emph[]` im Wort. Ein Index der Glyphen traegt Bearbeitungen seit dem
  letzten Satz nach und zaehlt getippten, noch nicht gesetzten Text als
  sichtbar, sonst loeschte Backspace kurz nach dem Tippen das falsche
  Zeichen. Typst zeigt bei Escapes wie `\#` auf den Backslash; der Index nimmt
  die ganze Sequenz.
- Schriften: `text.Font` behaelt seine Bytes, `text.Find` findet eine schon
  geladene Schrift an denselben Bytes wieder, `ui.Font.Data` gibt sie heraus.
  Ein Dokument bekommt alle in gift registrierten Schriften, ohne zweite
  Font-ID. Typst liest nur TTF/OTF; IBM Plex Mono (WOFF) sieht es nicht, und
  `font/inter` bringt keine Kursive mit, deshalb bleibt `_kursiv_` aufrecht.
- Kitchen Sink: `code-editor` (Basic, Go mit einem Tippfehler als Marke) und
  die neue Gruppe Documents mit `typst-editor` und `typst-pdf` (Viewer, PDF
  nach `os.TempDir()`, oeffnen mit open/xdg-open). Doku-Seiten, Screenshots
  und eine Beispielseite fuer `example-typst`; apigen kennt `ui/typstview`,
  `ui/syntax` und `typst`.
- `example-typst`: links `CodeEditor` mit `syntax.Typst` und den
  Diagnosen als Marken, rechts `typstview.Editor` auf demselben Dokument,
  in beide Richtungen synchron.
- Offen: Undo, Tabstopps, Bilder und Pakete fuer Typst, Caret im Viewer,
  Hugo-Build der Seite nicht geprueft (hugo fehlt auf dem Mac).
- Nachgezogen (03.11.2026), Anforderung: von einem leeren Dokument aus darf
  nichts, was Seite und Werkzeugleiste koennen, kaputtes Typst erzeugen;
  vorgegebener Quelltext darf es. Ein Zufallstest (`robust_test.go`) tippt,
  klickt, loescht, fuegt ein und formatiert von leer an und setzt nach jedem
  Schritt; eine zweite Fassung laesst die Seiten nachhinken wie beim schnellen
  Tippen und prueft jeden Zwischenstand mit einer eigenen Engine. Gefunden
  und behoben:
  - Fett/Kursiv nur noch als `#strong[]`/`#emph[]`: Sterne kippen, sobald ein
    Buchstabe sie beruehrt (`x*a*`) oder ein Absatz sie trennt.
  - Kleiner Strukturleser (`structure.go`): Inhaltsbloecke, Sterne-Gruppen,
    Ausdrucks- und Anweisungsenden, Kommentare, Raw, Strings, Marken.
  - Nahtpruefung nach jeder Bearbeitung: `//`, `*/`, `-?` maskiert; `(`, `[`,
    `.` hinter einem Aufruf maskiert (`#strong[x](y)` ist ein Fehler); Text
    hinter `#set …` bekommt eine eigene Zeile (sonst „expected semicolon“);
    Marken am Zeilenanfang (auch nach Enter und an Zellanfaengen) maskiert.
    Sterne einer vorgegebenen Quelle, die eine Bearbeitung in ein Wort
    stellen wuerde, werden vorher zum Aufruf.
  - Enter, Einfuegen mit Leerzeile: Fett/Kursiv am Caret wird geschlossen und
    nach dem Umbruch wieder geoeffnet.
  - Entf loeschte vor `\*` nur den Backslash; Escapes sind jetzt eine Einheit
    (auch `\\`, `\u{…}`, Paritaet der Backslashes).
  - Typst meldet als Laenge einer Glyphe die des gesetzten Textes: `"` als
    „““ hat drei Bytes und reichte in die folgende Quelle. Der Index kuerzt
    auf das Quell-Token (Anfuehrungszeichen, `~`, `--`, Minus).
  - Ueberschrift/Liste in einer Tabellenzelle beginnt am Zellanfang; nach
    einer Tabelle auf derselben Zeile mit Zeilenumbruch. Tabelle immer unter
    dem Absatz der obersten Ebene. Backspace/Entf ueber Code (Zellgrenze,
    `#set`-Zeile) tun nichts.
  - Caret startet am Ende, Alles-Auswaehlen nimmt den gezeigten Text (nicht
    die `#set`-Zeile davor).

## 42. Kiosk: gift als Betriebssystem-Oberflaeche eines Geraets

Anlass (01.11.2026): eine optionale Erweiterung fuer Anwendungen, die auf
einem Kiosk oder Geraet laufen (Pi mit Display 5, 7 und 10 Zoll) und direkt
hinein booten. Alles liegt im gift-Monolithen: die Fachanwendung und das, was
sonst ein Betriebssystem waere, nach dem Vorbild der Einstellungen von iOS und
iPadOS. Vorlage und Gegenbeispiel ist eventprint: dort steckt der Kiosk in
Bash-Skripten (Autologin-Benutzer, labwc-Konfiguration, xhost, polkit,
Provisionierung bei jedem Boot), WLAN laeuft ueber nmcli mit dem Passwort in
argv, Ethernet, statische Adressen, Updates, Neustart und Systeminfos fehlen,
und zurueck zum Desktop fuehrt kein Weg. Recherche unter
`research_notes/Kiosk Systemeinstellungen/`.

Nachtrag (05.12.2026): Installation und Updates des Programms laufen nur
noch ueber `cmd/kiosk-installer` (Abschnitt 53). "Install as Kiosk" in den
Einstellungen und `AppUpdater`/`Manifest` sind entfernt; was unten dazu
steht, ist Geschichte.

### Entscheidungen

- Die Anwendung laeuft im Kiosk immer als root. Keine Installskripte: die
  Anwendung wird auf dem Desktop gestartet, laeuft dort als Fenster ohne
  Rechte (nur lesend) und bietet "Als Kiosk installieren" an; das erhebt sich
  mit pkexec, kopiert das Programm nach `/usr/local/bin/<name>` und richtet
  den Kiosk ein.
- Kiosk-Boot ohne Kiosk-Benutzer und ohne Eingriff in lightdm/gdm: eine eigene
  Unit `<name>-kiosk.service` mit `Alias=display-manager.service`, die als
  root auf tty1 (PAM-Session ueber logind) labwc mit eigener Konfiguration
  startet (`labwc -C /etc/<name>/labwc -S <programm>`); labwc liefert
  Xwayland fuer Ebiten, Touch mit Mausemulation und `wlr-randr`. Boot zum
  Desktop heisst: diese Unit aus, den Display-Manager der Distribution wieder
  an. Beides schaltet die Anwendung selbst, in den Einstellungen.
- Systemdienste ueber D-Bus (`github.com/godbus/dbus/v5`, reines Go):
  NetworkManager, hostname1, timedate1, login1, systemd1. Kein Parsen
  lokalisierter Ausgaben, keine Geheimnisse in argv. Jede Netzwerkaenderung
  laeuft unter einem NetworkManager-Checkpoint mit Rollback, den die
  Oberflaeche wie eine Bildschirmaufloesung bestaetigen laesst.
- Updates: apt-get mit `APT::Status-Fd` fuer Fortschritt, getrennt nach
  Anwendung (eine Schnittstelle, die die Anwendung liefert), System
  (`update` + `full-upgrade`) und Release-Upgrade (Ubuntu
  `do-release-upgrade`; Pi OS unterstuetzt das nicht, dort nur ein Hinweis).
  Jede Art ist per Code erlaubt oder verboten.
- Zielsysteme: Raspberry Pi OS trixie und Ubuntu 26.04 LTS (Desktop, mit
  NetworkManager); macOS nur lesend; ein simuliertes System fuer Tests, die
  Kitchen Sink und die Doku.
- Groessenklassen nach iOS: kompakt (5 Zoll und kleiner) als
  Navigationsstapel wie auf dem iPhone, regulaer (7 Zoll und groesser) mit
  Seitenleiste und Detail wie auf dem iPad; Schwelle 680 logische Pixel
  Breite. Die Dichte eines Panels folgt aus seiner physischen Groesse.
- PIN nach dem Vorbild der Bildschirmzeit: optional per Code oder in den
  Einstellungen gesetzt, schuetzt waehlbare Bereiche, Sperrzeiten nach der
  Tabelle von iOS; gespeichert als PBKDF2-Hash.

### Pakete

- `kiosk/system`: die Abstraktion des Betriebssystems, ohne Oberflaeche.
  Info, Speicher und Aufraeumen, Netzwerk, Updates, Strom, Start (Kiosk oder
  Desktop, Installation), Anzeige, Zeit. Backends `linux` (Pi OS, Ubuntu),
  `darwin` (lesend), `Simulated`.
- `kiosk`: der Rahmen. Er zeigt die Anwendung, oeffnet die Einstellungen,
  sperrt sie mit der PIN und traegt die Seiten der Anwendung ein.

### Stand (01.11.2026)

- `kiosk/system`: Schnittstelle `System` mit Info, Speicher und Aufraeumen
  (apt-get clean, Journal auf 50 MB, systemd-tmpfiles, nie /tmp leeren, dort
  liegen die Sockets von labwc und Xwayland), Netzwerk ueber NetworkManager
  (Schnittstellen, WLAN suchen, beitreten mit Erkennung des falschen
  Passworts ueber den StateReason, ein nie verbundenes Profil wird wieder
  geloescht, Vergessen, IPv4 automatisch oder fest unter einem Checkpoint
  mit 60 s Rollback; GetSettings laesst die Geheimnisse weg, sie werden vor
  Update geholt), Updates ueber apt-get mit Status-Fd und einem
  block-Inhibitor von logind, Release-Upgrade nur Ubuntu, Strom ueber
  logind, Hostname ueber hostnamed samt 127.0.1.1 in /etc/hosts, Zeit ueber
  timedated, Anzeige ueber wlr-randr und /sys/class/backlight, Installation
  und Bootart ueber systemd (EnableUnitFiles/DisableUnitFiles, Alias
  display-manager.service). Backends Linux, macOS (lesend), andere
  (fast nichts) und `Simulated`.
- `kiosk`: `Config`, `Kiosk`, `Run`. Einstellungen kompakt
  (NavigationStack) und regulaer (Seitenleiste 320 px plus Stapel), Seiten
  Info, Name, WLAN, Netzwerkdetail, anderes Netzwerk, Ethernet,
  Schnittstelle mit IPv4 (Maske als 255.255.255.0 oder Praefix), Allgemein,
  Softwareupdate (Programm, System, Release), Speicher (Balken nach
  Kategorie, Aufraeumen), Datum & Uhrzeit, Zeitzone, Start (installieren,
  Kiosk oder Desktop, jetzt wechseln), Anzeige (hell/dunkel, Helligkeit,
  Drehung), Code-Sperre (setzen, aendern, Bereiche) und die Seiten der
  Anwendung. PIN als PBKDF2 (200 000 Runden) in `<DataDir>/kiosk.json`,
  Sperrzeiten nach iOS, ueber Neustarts erhalten. Ohne root laufen
  Installation und Bootart ueber `pkexec /usr/bin/env GIFT_KIOSK_ACTION=...
  <programm>`; ein Argument wuerde am flag.Parse der Anwendung scheitern.
- `ui.Row.Leading` fuer die farbigen Kacheln, `backend.Config.Density` fuer
  eine Dichte des Programms (Kiosk: 2 bis 5,5 Zoll, sonst 1).
- `cmd/example-kiosk`: Werkstueckzaehler mit den Einstellungen, `-simulate`.
- Geprueft: Tests ohne Fenster gegen `Simulated` (oeffnen, beide Layouts,
  falsches WLAN-Passwort, feste Adresse mit Behalten, PIN, Updates), Parser,
  erzeugte Dateien, `-race`. Auf dem Pi 500 lesend als root (Info,
  Speicher, Schnittstellen, WLAN-Suche 3,8 s, Uhr, 485 Zeitzonen) und das
  Beispiel als Fenster im Desktop, ohne root, beide Layouts. macOS lesend.
- Auf dem Pi 500 (01.11.2026, mit Erlaubnis): als root installiert (1,1 s,
  lightdm aus, Kiosk-Unit an, Alias umgehaengt), sofort in den Kiosk
  gewechselt (bereit nach 1,4 s: labwc als root auf tty1, Xwayland, die
  App vollflaechig, Einstellungen mit root-Rechten), ueber Einstellungen,
  Start, "Switch to the Desktop Now" zurueck (lightdm, VT 7, Alias, die
  Konsole auf tty1), danach alles wieder entfernt. Zwei Befunde dabei: die
  Sitzung auf tty1 wurde nicht aktiv, solange der Desktop auf VT 7 vorn war,
  und labwc wartete auf den Sitz (jetzt `ExecStartPre=-/usr/bin/chvt 1`);
  der Kiosk nahm getty@tty1 per Conflicts weg und der Rueckweg holte ihn
  nicht zurueck (SetBoot startet ihn jetzt). Ausserdem lehnte labwc die
  leere Titelleiste in rc.xml ab.
- Nicht geprueft: schreibende Netzwerkpfade gegen NetworkManager (eth0 des
  Testgeraets haengt im MSR-Netz), ein echter apt-Lauf, Installation ueber
  pkexec mit Passwortdialog, ein Neustart in den Kiosk, Ubuntu 26.04.
- Offen: WLAN-Land auf dem Pi (rfkill bis gesetzt), Bildschirmabschaltung
  nach Leerlauf, Ubuntu Server ohne NetworkManager, Anzeige in der Doku mit
  Screenshots.

### Stand (01.12.2026): der Rahmen nach iPadOS

Anlass: eventprint soll auf den Kiosk von gift umziehen, aber der Rahmen
(die Anwendung bildschirmfuellend, ein Zahnrad oder fuenf Tipps in einer
Ecke, die Einstellungen als Overlay mit "Done") war zu wenig. Jetzt ist er
wie iPadOS:

- Statusleiste oben: Uhrzeit und Datum links, rechts die Eintraege des
  Programms (`Config.Status`), Ethernet und WLAN. Ein `ticker` weckt sie zur
  naechsten vollen Minute; mit jeder Minute liest sie die Schnittstellen neu.
- Kontrollzentrum (`pull`), von der Statusleiste heruntergezogen oder mit
  einem Tipp geoeffnet: geschlossen ist der Knoten nur der Streifen der
  Statusleiste, damit er nichts darunter abfaengt; gezogen, offen oder in
  Bewegung das ganze Fenster mit abgedunkeltem Grund. Das Panel folgt dem
  Finger (unten mit Gummiband), beim Loslassen entscheidet die Wurfrichtung
  (1,2 Hoehen/s) oder die halbe Strecke; ein Finger, der vor dem Loslassen
  80 ms stand, wirft nichts. Inhalt: WLAN (schaltet), Ethernet, Dunkelmodus,
  Einstellungen, Helligkeit, die `Config.Controls` des Programms; die Namen
  oeffnen ihre Seite der Einstellungen. Schalter pruefen die PIN ihres
  Bereichs (`unlockThen`).
- Home: keine Symbolgitter, sondern `Config.Home` auf einem Hintergrund
  (`Config.Wallpaper`, sonst ein Verlauf nach dem Theme in Kraft).
- Dock aus Glas unten mit `Config.Apps` und Einstellungen; im kompakten
  Layout kleiner und ohne Namen. Eine App waechst aus ihrem Symbol (Skalierung
  in den Proportionen des Fensters, die Farbe des Symbols blendet aus) und
  schrumpft beim Wischen oder Tippen auf den Home-Balken dorthin zurueck;
  danach bleibt sie versteckt montiert (`Element.Hidden`) und zeigt beim
  naechsten Oeffnen, was sie zeigte. Einstellungen sind eine dieser Apps, ohne
  "Done".
- API: `Config.Home/Apps/Wallpaper/Status/Controls`, `App`, `StatusItem`,
  `Control`, `Kiosk.Open/Home/OpenSettings/CloseSettings/ShowControlCenter/
  SizeClass`. Entfallen: `Config.App`, `Config.Entry` mit Zahnrad und
  Fuenf-Tipp-Ecke.
- Befund unterwegs: `PaintContext.PushClip` nimmt Geraetepixel; der Zoom
  hatte das Rechteck in logischen Pixeln geschnitten, was bei Dichte 2 nur ein
  Viertel der App zeigte. Test mit Dichte 2 haelt es fest.
- Geprueft: Tests ohne Fenster (Dock oeffnet Einstellungen, Home-Balken
  schliesst, Herunterziehen und WLAN schalten, zu kurzes Ziehen federt zurueck
  und ein Wurf oeffnet, Name oeffnet Ethernet, App behaelt ihren Zustand, PIN
  vor dem WLAN-Schalter, Zoom bei Dichte 2), Fenster auf dem Mac ueber
  giftauto in beiden Groessenklassen, hell und dunkel.
- Nachtrag (01.12.2026): was offen war.
  - Gefuehrter Zugriff (`Kiosk.StartGuidedAccess`, `GuidedAccess{StatusBar}`,
    `EndGuidedAccess`, `GuidedApp`) fuer den Gastbetrieb: eine App
    bildschirmfuellend, ohne Dock, Kontrollzentrum und Home-Balken. Fuenf
    Tipps in zwei Sekunden in der Ecke oben links (wie bisher in eventprint)
    beenden ihn nach dem Code, ohne Code nach einer Rueckfrage. Haelt bis zum
    Ende oder bis zum Programmende, nicht ueber einen Neustart. Dazu
    `App.Hidden` (nicht im Dock) und `App.Dark` (helle Status- und
    Home-Leiste).
  - Der Home-Balken ist Teil der App-Ebene: die App schrumpft mit dem Finger
    und folgt ihm (der untere Rand bleibt unter dem Finger), losgelassen ueber
    12 % der Hoehe oder mit mehr als 600 px/s nach oben geht sie ins Symbol,
    sonst zurueck; ein Tipp schliesst. Der Schluss startet an der Stelle, an
    der der Finger sie liess.
  - Texte ueber `github.com/worldiety/i18n` (Englisch, Deutsch) unter
    `gift.kiosk.*` in `i18n.Default`; `Config.Language`, sonst LC_ALL,
    LC_MESSAGES, LANG, sonst Englisch; `Kiosk.Bundle` und `Language`.
    Datum, Groessen und Zahlen nach Sprache, bekannte Texte des Systems
    (Speicherkategorien, Hinweise zum Versionsupgrade) uebersetzt, der Rest
    des Systems bleibt englisch. Aktionen und Schalter haben feste Schluessel
    (`kiosk.action.apply` statt des Titels). Fehler der PIN, der Formulare
    und von pkexec sind jetzt Werte, die die Oberflaeche uebersetzt.
  - Neue Abhaengigkeiten: worldiety/i18n, worldiety/option, x/text 0.43
    (und damit x/sync 0.24).
  - Geprueft: Tests ohne Fenster (Wischen kurz und lang, gefuehrter Zugriff
    mit und ohne Code, Deutsch, Sprache aus der Locale). Nicht geprueft: das
    Fenster (kein Bildschirm verfuegbar), der Pi (nicht erreichbar).

- Nachtrag (01.12.2026): was eventprint brauchte, um auf den Kiosk
  umzuziehen.
  - Gefuehrter Zugriff ohne Fuenf-Tipp-Ecke: das Kontrollzentrum kommt auch
    dort herunter, zeigt aber nur die Uhrzeit, die `Control.Guided` des
    Programms und einen Knopf zum Beenden (`GuidedAccess.End`); jedes fragt
    jedes Mal nach dem Code, und das Kontrollzentrum schliesst, bevor ein
    Steuerelement laeuft. Ohne Code fragt Beenden nur nach. Ein Programm mit
    eigenem Code (eventprint: Betreuer-PIN mit Argon2 und eigener Sperre, die
    zugleich Rechte freischaltet) gibt `GuidedAccess.Digits` und `Unlock`;
    `Ended` meldet das Ende ueber das Kontrollzentrum.
  - `Config.Overlay` (Ebene des Programms ueber allem ausser
    Kontrollzentrum und Code, auch im gefuehrten Zugriff, fuer Dialoge und
    Hinweise), `Config.Root` (gemeinsame Zustaende in der Wurzel),
    `Config.Theme` (Theme des Programms, neu bei Erscheinungsbild und
    gefuehrtem Zugriff), `Config.Start` und `Config.Window` (die `gift.App`
    vor dem Fenster, die Backend-Konfiguration mit eigenem `OnUpdate`),
    `Kiosk.OpenPage`.
  - Anzeige: Erscheinungsbild Automatisch (20 bis 7 Uhr dunkel), Hell,
    Dunkel; Glas mit Toenung und "Transparenz reduzieren"
    (`Kiosk.Appearance`, `Kiosk.GlassBackground`, das Dock folgt). Die
    Minute der Statusleiste schaltet das automatische Erscheinungsbild um.
  - Linux ohne root: `CanWifi` und `CanNetwork` fragen NetworkManager
    (`GetPermissions`), ob polkit dem Programm die Aktionen ohne Rueckfrage
    erlaubt; eventprint laeuft als Dienstnutzer mit einer polkit-Regel.
  - Geprueft: Tests ohne Fenster (Ende mit PIN, ohne PIN, mit Code des
    Programms und falschem Code, Overlay ueber Apps und im gefuehrten
    Zugriff, Erscheinungsbild und Glas, `OpenPage`). Nicht geprueft: Fenster,
    Pi, `GetPermissions` auf einem echten System.

## 43. Native Benachrichtigungen

Anlass (01.11.2026): Benachrichtigungen ausserhalb des Programmfensters, wie
sie auch der Sperrbildschirm zeigt. Ziel sind macOS, Windows 11 und Linux mit
GNOME und KDE; ein System ohne Unterstuetzung tut nichts. Windows steht damit
zum ersten Mal auf der Liste, entgegen Abschnitt 1 und der Begruendung in
`clipboard`; das braucht eine Windows-Testmaschine.

### Der gemeinsame Nenner

| Funktion | macOS | Windows 11 | GNOME | KDE |
|---|---|---|---|---|
| Titel und Text, Klartext | ja | ja | ja | ja |
| Name und Icon aus der Registrierung | Bundle | AUMID | desktop-entry | desktop-entry |
| Ersetzen und Zurueckziehen per ID | identifier | Tag | replaces_id | replaces_id |
| Klick, solange die App laeuft | Delegate | Activated | Aktion "default" | Aktion "default" |
| Knoepfe | nur vorab registriert | ja | ja | ja |
| Bild, Ton, Dringlichkeit, Ablauf | uneinheitlich | | | |
| Klick nach Programmende | automatisch | COM-Aktivator | D-Bus-Aktivierung | |

`notify` verspricht genau die ersten vier Zeilen. Der Sperrbildschirm ist
ueberall Einstellung des Benutzers; KDE Plasma zeigt dort nach heutigem Stand
gar keine Inhalte.

### Linux: ein eigener D-Bus-Client

Die Desktop Notifications Specification ueber den Session-Bus, die GNOME
Shell, KDE Plasma und die kleinen Server (dunst, mako, xfce4-notifyd)
umsetzen. Ohne cgo gab es drei Wege: godbus/dbus (reines Go, aber das erste
Modul, das dieses Projekt fuer ein Plattformmerkmal aufnimmt), libdbus per
purego (Callbacks und eine eigene Main-Loop) oder ein eigener Client.
Entschieden ist der eigene, weil der Bedarf klein ist: eine Verbindung,
EXTERNAL-Authentifizierung ueber einen Unix-Socket, fuenf Aufrufe, zwei
Signale.

Nachtrag (02.11.2026): Wire-Format und Verbindung sind nach
`internal/dbus` umgezogen, weil `tray` (Abschnitt 47) sie ebenfalls braucht,
und haben dort eine Serverseite bekommen (`export.go`: exportierte Objekte,
Properties, Introspection, Signale senden). In `notify` bleibt nur
`freedesktop.go`. Die Dateinamen unten sind die von damals.

- `wire.go`: alle Typen ausser UNIX_FD, beide Byte-Reihenfolgen beim Lesen,
  die Grenzen der Spezifikation (64 MiB je Array, 128 MiB je Nachricht,
  Tiefe 64). Getestet gegen von Hand ausgerechnete Byte-Layouts und gefuzzt.
- `conn.go`: Adresse (`DBUS_SESSION_BUS_ADDRESS`, sonst
  `$XDG_RUNTIME_DIR/bus`), SASL EXTERNAL, Hello, ein Lese-Goroutine fuer
  Antworten und Signale, `Peer.Ping` wird beantwortet. Jeder Aufruf hat zwei
  Sekunden.
- `freedesktop.go`: AddMatch vor GetCapabilities, Notify mit `desktop-entry`
  als Hint, die ID der Anwendung wird auf die Nummer des Servers abgebildet
  (`replaces_id`). Kann der Server Markup (`body-markup`, GNOME und KDE),
  wird der Text maskiert, sonst verschwaende bei "a < b" der Rest. Die
  Aktion "default" wird nur mit OnClick und nur bei der Faehigkeit
  `actions` gesendet. Ein Klick geht ueber `Config.Post` auf den
  UI-Executor.
- Alles ausser dem Oeffnen des Sockets ist ohne Build-Tag und laeuft auf dem
  Mac mit `go test ./notify/ ./internal/dbus/`, gegen einen Bus im Test ueber `net.Pipe`.
- Geprueft am 01.11.2026 in einem Container (Debian trixie, linux/arm64)
  mit `dbus-daemon` und dunst: Anzeigen, Ersetzen unter derselben Nummer,
  Klick per `dunstctl action` bis in OnClick, Zurueckziehen.
  `GIFT_NOTIFY_DBUS=1 go test ./notify/ -run DBus -v` wiederholt das auf
  einem echten Desktop.
- Nicht geloest: das Fenster nach vorne holen. GNOME und KDE schicken ein
  ActivationToken fuer xdg-activation, Ebitengine kann damit nichts
  anfangen. Flatpak und Snap brauchten stattdessen das Portal
  `org.freedesktop.portal.Notification`. Geht die Busverbindung verloren,
  wird nicht neu verbunden; jedes Show liefert dann einen Fehler und loggt
  ihn.

### macOS: umgesetzt (01.11.2026)

- `notify/platform_darwin.go`: UNUserNotificationCenter ueber purego/objc.
  Zuerst die Pruefung auf ein Bundle (`bundleIdentifier`, Pfad auf `.app`),
  sonst `ErrUnsupported` statt SIGABRT; `TestNotABundleIsUnsupported` laeuft
  in jedem `go test` auf dem Mac. Ein Delegate (`objc.RegisterClass`) zeigt
  Banner auch bei aktiver App und reicht den Klick auf die Nachricht ueber
  `Post` weiter; die Bloecke des Systems ruft `callBlock` ueber das
  Block-ABI auf, weil purego nur eigene Bloecke aufrufen kann. Vor jedem
  Show wird die Erlaubnis abgefragt, nicht gemerkt.
- Jedes Show ist eine neue Anfrage mit eigener Kennung; eine bereits
  gezeigte ID wird danach entfernt. Zwei Anfragen unter derselben Kennung im
  Abstand von 2 ms haben auf macOS 27.2 beide verloren (`CancellationError`
  in usernoted), obwohl das Ersetzen per Kennung der dokumentierte Weg ist.
- `cmd/giftbundle`: Wrapper fuer `go run -exec` und `go test -exec`. Bundle
  unter `~/Library/Application Support/gift/bundles/<id>.app`,
  `Info.plist` mit `NSHighResolutionCapable`, Ad-hoc-Signatur,
  `lsregister -f`, dann `exec`. Auf anderen Systemen startet es das Binary
  unveraendert.
- `cmd/example-notify`: Erlaubnis, Anzeigen oder Aktualisieren unter einer
  ID, Zurueckziehen, Klickzaehler.
- Der Klick kommt auf der Main-Queue an, die nur der Haupt-Thread bedient.
  Eine Ebitengine-App tut das (NSApplication), ein Testbinary nicht; der
  Test parkt deshalb den Haupt-Thread in `dispatch_main`. Ohne das meldete
  usernoted den Klick an den Prozess, und der Delegate sah ihn nie.
- Geprueft auf diesem Mac (macOS 27.2): Erlaubnisfrage, Zustellung als
  Banner, auf dem Sperrbildschirm und in der Mitteilungszentrale (laut Log
  von usernoted), Ersetzen, Klick bis in OnClick, Zurueckziehen.

### macOS: Ergebnis der Recherche

`UNUserNotificationCenter` ueber purego/objc ist moeglich (Blocks und
`objc.RegisterClass` fuer den Delegate sind da), verlangt aber eine
Identitaet, die ein nacktes Go-Binary nicht hat:

- Ein `.app`-Bundle mit `CFBundleIdentifier` (dazu `CFBundleExecutable`,
  `CFBundlePackageType=APPL`), bei LaunchServices registriert (`open` oder
  `lsregister -f`) und nicht unter `/var/folders`, wo `go run` baut.
  Ohne Bundle bricht schon `currentNotificationCenter` den Prozess mit
  SIGABRT ab; vorher muss `[[NSBundle mainBundle] bundleIdentifier]`
  geprueft werden.
- Eine Signatur ist noetig, ad hoc genuegt (`codesign --force -s -` ueber das
  ganze Bundle, nach dem Schreiben der Info.plist). Die Ad-hoc-Signatur des
  Go-Linkers allein deckt das Bundle nicht ab. Developer ID,
  Notarisierung und Hardened Runtime braucht nur die Weitergabe an Dritte
  (Gatekeeper). Time-sensitive und kritische Mitteilungen brauchen
  Entitlements und damit ein echtes Zertifikat.
- Ein in das Binary eingebettetes `__TEXT,__info_plist` hilft nicht: es
  braucht externes Linken (cgo) und ergibt keinen LaunchServices-Eintrag.
  `osascript` erscheint als Skripteditor, `NSUserNotification` ist
  veraltet und auf macOS 26 unzuverlaessig.
- Vorschlag fuer die Entwicklung: ein Wrapper fuer `go run -exec`, der das
  Binary in ein festes Bundle unter `~/Library/Application Support` legt,
  ad hoc signiert, registriert und direkt startet.

### Windows 11: umgesetzt und geprueft (01.11.2026)

- `notify/platform_windows.go`: WinRT-Toasts ueber syscall und
  handgeschriebene Vtables, alle Aufrufe auf einem Worker-Thread im MTA
  (`RoInitialize`). IIDs und Vtable-Reihenfolgen gegen die generierten
  Bindungen von microsoft/windows-rs geprueft. Tag pro ID in der Gruppe
  "gift", Ersetzen nativ ueber denselben Tag, Zurueckziehen ueber
  `History.RemoveGroupedTagWithId`. Vor jedem Show wird
  `ToastNotifier.Setting` gelesen (`ErrNotPermitted`).
- Klicks ueber COM statt ueber das Activated-Event: `CustomActivator` in der
  Registry, `CoRegisterClassObject` fuer eine aus der AUMID abgeleitete
  CLSID (UUID v5), statische IClassFactory und
  INotificationActivationCallback mit `windows.NewCallback`. Das deckt auch
  Klicks im Benachrichtigungscenter ab, solange die App laeuft; ohne
  `LocalServer32` tut ein Klick nach Programmende nichts. Beim Klick holt
  `SetForegroundWindow` das erste sichtbare Fenster des Prozesses nach vorn.
- `notify/registry_windows.go`: `DisplayName`, `CustomActivator`, `IconUri`
  (neues `Config.Icon`), nur geschrieben, wenn sie sich unterscheiden;
  `notify.Unregister` loescht den Schluessel. Ein Prozess mit Adminrechten
  bekommt `ErrUnsupported`.
- `notify/toast.go` ohne Build-Tag: Toast-XML mit Escaping, Entfernen von
  Steuerzeichen und Kuerzen auf 4 900 Bytes nach dem Escaping, Pruefung der
  AUMID, Ableitung der CLSID. Laeuft in jedem `go test`.
- `golang.org/x/sys` ist jetzt direkte Abhaengigkeit (war indirekt).
- Geprueft auf Windows 11 26H2 (Build 26300.9818, amd64, ohne
  Adminrechte): Mit dem Registry-Eintrag allein, ohne Verknuepfung, Paket
  oder Signatur, erscheint der Toast, und der Klick kommt ueber den
  COM-Activator in `OnClick` an. Die Berichte, 25H2 zeige so keine Banner
  mehr, treffen hier nicht zu; der Tray-Fallback bleibt zurueckgestellt.
- `ToastNotifier.Setting` ist fuer eine App ohne Paket nicht lesbar: der
  Aufruf scheitert mit `0x80070490` (ERROR_NOT_FOUND), obwohl der Toast
  erscheint. Der erste Lauf brach deshalb ab, bevor ein Toast gezeigt
  wurde. Jetzt gilt nur noch eine gelesene Sperre durch Benutzer oder
  Gruppenrichtlinie als `ErrNotPermitted`; ERROR_NOT_FOUND wird still
  hingenommen, andere Fehler und DisabledByManifest einmal geloggt. Folge:
  Hat der Benutzer die Toasts abgeschaltet, meldet gift unter Windows
  wahrscheinlich kein `ErrNotPermitted`, und `Authorize` antwortet `true`.
- Mit `example-notify.exe` ebenfalls bestaetigt: Ersetzen per Tag (nur ein
  Eintrag im Benachrichtigungscenter), `Withdraw`, und ein Klick holt das
  Fenster nach vorn, auch aus dem minimierten Zustand.

### Windows 11: Ergebnis der Recherche

WinRT-Toasts (`ToastNotificationManager.CreateToastNotifier(AUMID)`) ueber
syscall auf `combase.dll` und COM-Vtables von Hand. Weder MSIX noch eine
Signatur sind noetig; die Signatur wird erst fuer MSIX oder ein Sparse
Package Pflicht und betrifft beim nackten .exe nur SmartScreen. Noetig ist
eine AUMID, die Windows aufloesen kann:

- Eine nirgends registrierte AUMID wird seit Windows 10 1709 still
  verworfen: `Show` meldet Erfolg, angezeigt wird nichts.
  `SetCurrentProcessExplicitAppUserModelID` allein reicht nicht.
- Dokumentiert sind zwei Wege, beide pro Benutzer und ohne Adminrechte zur
  Laufzeit zu schreiben: der Registry-Schluessel
  `HKCU\Software\Classes\AppUserModelId\<AUMID>` (`DisplayName`, `IconUri`,
  `CustomActivator`; so machen es Windows App SDK, Community Toolkit und
  go-toast v2) oder eine Startmenue-Verknuepfung mit
  `System.AppUserModel.ID`. Zwei Berichte aus Sept./Okt. 2026 sehen auf
  Windows 11 25H2 (Build 26200) mit der Registry allein keine Banner mehr,
  mit Verknuepfung schon. gift sollte beides anlegen, abschaltbar, mit einer
  Funktion zum Entfernen.
- Der In-Process-Event `Activated` kommt ohne COM-Aktivator, solange die App
  laeuft und das Banner sichtbar ist. Klicks aus dem Benachrichtigungscenter
  und nach Programmende brauchen `INotificationActivationCallback` mit CLSID
  und `LocalServer32`.
- Ein erhoehter Prozess (Administrator) kann keine Toasts zeigen.
- Rueckfall ohne jede Registrierung: `Shell_NotifyIcon` mit `NIF_INFO`.
  Windows 11 zeigt daraus ein kurzes Banner ohne Eintrag im Center, unter
  dem `FileDescription` des Programms.
- Ob die Registry allein auf aktuellem 25H2 genuegt, muss auf einer echten
  Maschine geprueft werden, einmal mit und einmal ohne Verknuepfung.

### Entscheidungen fuer macOS und Windows (01.11.2026)

- macOS: Ein Show vor der Antwort auf die Berechtigungsfrage oder nach einem
  Nein wird mit `ErrNotPermitted` verworfen, nicht zurueckgehalten.
  `Notifier.Authorize` stellt die Frage zu einem Zeitpunkt, den die
  Anwendung waehlt; sonst stellt sie das erste Show.
- Windows: nur der Registry-Eintrag, nie eine Startmenue-Verknuepfung.
  Scheitert das auf 25H2, wird die Sprechblase am Tray-Icon vorgezogen.
- Windows: `Config.AppID` ist Pflicht und wird nicht abgeleitet.
- Windows wird auf einem echten PC des Nutzers geprueft; die Test- und
  Beispielprogramme werden auf dem Mac gebaut (`GOOS=windows`).
- Reihenfolge: gemeinsame Vorarbeit und macOS zuerst, dann Windows.

## 44. Charts nach Swift Charts, mit Luecken, Zoom und M4

Anlass (02.11.2026): Diagramme nach dem Vorbild von Swift Charts, mit
fehlenden Werten, an denen eine Linie nicht durchgezogen wird, mit Drill-down
(Zoom), und geschuetzt gegen zu viele Punkte; Vorbild fuer Letzteres sind die
Iterator-API und der M4-Algorithmus von nago (`pkg/ndb/tsdb`,
`pkg/timeseries`). Paket `ui/charts`.

- Marks wie Swift Charts: `Line`, `Area`, `Bar`, `Scatter` (PointMark),
  `RuleY`/`RuleX`, `BandY`/`BandX` (RectangleMark ueber den ganzen Plot);
  `ChartView` mit Domains, Titeln, Formaten, `Categories`, `TimeAxis`,
  Legende, Inspektion, `Visible`/`OnVisibleChange` fuer gekoppelte Charts.
  Swift Charts kennt weder Luecken noch Pinch-Zoom; beides ist hier dazu.
- Fehlende Werte sind NaN oder Inf (wie in nago), dazu `MaxGap` fuer Daten,
  die fehlende Werte weglassen. Ein einzelner Wert zwischen zwei Luecken wird
  ein Punkt.
- M4 mit Luecken: pro Pixelspalte erster, letzter, kleinster, groesster Wert;
  eine Spalte mit fehlenden Werten liefert den Lauf davor, einen Bruch, die
  Extreme dazwischen, einen Bruch und den Lauf danach, hoechstens zwoelf
  Punkte. nagos M4 vergleicht NA-Werte wie Zahlen und verliert sie. `M4` ist
  exportiert, damit eine Quelle es dort laufen laesst, wo die Punkte liegen.
- Schutz gegen zu viele Punkte, je nach Herkunft:
  - `Data` (Speicher) haelt einen Segmentbaum ueber Blaetter von 64 Punkten
    mit den Indizes von Minimum und Maximum und die Liste der fehlenden
    Werte: hoechstens ein halbes Byte je Punkt, M4 jeder Spanne in
    O(Breite · log n); 10 Mio. Punkte auf 1600 Spalten in 1,4 ms auf M1,
    ohne Allokation. Das Ergebnis ist bit-gleich zum Streaming-M4 (Test).
  - `Source` (Datenbank) laeuft auf eigener Goroutine; der Chart reduziert
    beim Eintreffen mit konstantem Speicher, hat hoechstens eine Anfrage
    offen, bricht ueberholte ab (auch bei Quellen, die ctx ignorieren),
    holt eine halbe Breite Vorrat je Seite und zeigt bis zur Antwort das
    Alte. Panics der Quelle werden zur Fehlermeldung im Chart; eine
    fehlgeschlagene Anfrage wird erst wiederholt, wenn etwas anderes
    gebraucht wird.
  - `Func` wird einmal je Spalte ausgewertet.
  - `Budget` (200.000) begrenzt alle Marks zusammen; viele Serien werden
    groeber statt mehr.
  - Absurde Werte (1e300) werden vor float32 begrenzt und geclippt.
- Zoom: Pinch, Doppeltipp, Mausbereich (Brush), Strg/Cmd+Rad,
  Trackpad seitwaerts, Finger-Pan mit Schwung im gezoomten Zustand,
  Pfeile, +/-, 0/Home, Reset-Knopf. Ohne Zoom geht ein vertikaler Finger
  und das Rad ohne Taste an den Scroll-Container weiter. Die y-Achse passt
  sich dem Sichtbaren an und gleitet (Feder).
- Das Layout haengt an der Zeit (animierter Bereich); es wird ueber den
  Timer des Plot-Knotens weitergetrieben, nicht ueber RequestLayout je
  Frame, damit ein Frame zur selben Zeit nichts auslegt (sonst kommt
  gifttest.Settle nie zur Ruhe). Weil ein Knoten nur einen Timer hat, liegen
  die Gesten wie bei der Karte auf einem eigenen Kind.
- Linien sind antialiasierte Dreiecke (`OpTriangles`, Federrand von einem
  Geraetepixel), Gehrung bei sanften Knicken, verlaengerte Enden bei den
  scharfen der M4-Spalten; Flaechenverlaeufe exakt als Farbe als lineare
  Funktion der Hoehe je Vertex.

Nachgezogen (02.11.2026):

- `ChartView.Stacking`: `Stacked` (Vorgabe wie Swift Charts), `Normalized`
  (Anteile, Achse in Prozent), `Grouped` (nebeneinander), `Unstacked`.
  Balken stapeln je x, positiv nach oben, negativ nach unten; zu duenne
  Balken stapeln je Pixelspalte mit dem groessten Wert jeder Reihe, eine
  obere Schranke statt eines Breis. Flaechen stapeln, indem jede die
  vorigen an ihren eigenen Punkten linear liest; die Reihen brauchen also
  keine gemeinsamen x. Linien stapeln nie.
- `BarMark.ValueLabels`: im Segment bei gestapelten, darueber sonst;
  ausgelassen, wenn sie nicht passen oder mehr als hundert sind.
  `Annotation(x, y, text)` mit `Position` und Punkt.
- `Sector` (SectorMark): Kreis oder Ring (`InnerRadius`), im Uhrzeigersinn
  ab zwoelf Uhr, `AngularInset` als parallele Luecke, `Percent`/`Label` im
  Stueck, `ChartView.Center` fuer die Mitte. Hover und Tippen heben das
  Stueck heraus, blenden die anderen ab und zeigen Wert und Anteil.
- `ZoomY`: Pinch skaliert beide Achsen, die Maus zieht ein Rechteck,
  gezoomt wird in jede Richtung verschoben; das Ganze des y-Zooms ist die
  Achse, die beim ersten Zoom gepasst hat, und der Reset gleitet zurueck
  zur Anpassung.
- `ChartView.Inspect` mit `OnInspect` koppelt die Inspektion mehrerer
  Charts wie `Visible` mit `OnVisibleChange` den Zoom. Ein vorgegebener
  Bereich, der nur ein Schritt einer Geste ist, wird sofort uebernommen,
  sonst folgte der zweite Chart einem Pinch mit Verzug.
- Die Inspektion fuehrt eine Reihe einmal, auch wenn eine Flaeche und
  ihre Linie sie zeigen.

Offen: Beschriftungen an beliebigen Marks ueber eine eigene View (Swift
erlaubt beliebige Views als Annotation), Achsen mit logarithmischer
Skala, eine zweite y-Achse.

## 45. SVG-Bilder

Anlass (02.11.2026): eine Komponente, die SVG-Dateien zeigt, mit einem leicht
erreichbaren Subset der ueblichen Grundfunktionen; Testbild ist der
Ghostscript-Tiger. Paket `ui/svg`.

- Der Tiger steht unter AGPL-3.0, gift unter BSD-2: er wird nicht
  eingecheckt, weder als Datei noch als Golden oder Screenshot. Getestet
  wird mit ihm lokal (240 Pfade, alles gezeichnet, nichts uebersprungen),
  eingecheckt sind eigene Testbilder.
- Swift: SwiftUI zeigt SVG nur aus dem Asset-Katalog (Xcode bewahrt die
  Vektordaten); eine zur Laufzeit gelesene Datei zeichnet es nicht, dafuer
  nimmt man WKWebView oder Bibliotheken wie SVGKit oder exyte/SVGView.
- Lesen mit `encoding/xml`, Elemente fremder Namensraeume (Inkscape)
  fallen mit ihrem Inhalt weg. Die Pfaddaten liest `iconsvg.ParsePathData`
  des Icon-Generators, mit seinen Boegen und Kurzformen; Even-Odd loest
  dessen `Orient` beim Lesen, exakt fuer Konturen, die sich nicht kreuzen.
  Abschnitt 21 haelt den SVG-Parser aus dem Frame-Pfad; das bleibt so: hier
  wird einmal beim Laden geparst, im Frame nur ein fertiges Raster gezeigt.
- Gezeichnet: path, rect (rx/ry), circle, ellipse, line, polyline, polygon,
  g, svg, use (Element oder symbol), defs; Farben (hex, rgb(), CSS-Namen,
  currentColor), Opazitaeten, lineare und radiale Verlaeufe (Units,
  Transform, Spread, href-Vererbung), Striche mit Joins, Caps, Miterlimit,
  Dash; transform, opacity (in die Kinder multipliziert), display,
  visibility, clip-path (userSpaceOnUse), style-Attribut,
  preserveAspectRatio. Ausgelassen und in `Skipped` gemeldet: text, image,
  filter, mask, pattern, Stylesheets.
- Raster auf der CPU mit `x/image/vector` (Abdeckung, Nonzero) je Form im
  Begrenzungsrechteck, selbst gemischt mit Farbe oder Verlauf, Opazitaet und
  Clip-Masken; Striche als Vereinigung gleich orientierter Stempel wie in
  internal/icon, damit halbtransparente Striche keine Naehte haben.
  Haarlinien unter einem Viertelpixel werden blasser statt duenner.
- Die View rastert in Geraetepixeln; bis 160x160 sofort, groessere auf
  einer Goroutine (Token des Komponentenzustands), bis dahin das alte Raster
  skaliert. Jedes Image haelt seine letzten vier Raster, damit dasselbe Icon
  in jeder Zeile einer Liste einmal gerastert wird. `Tint` wie SwiftUIs
  Template-Modus. Tiger: 29 ms bei 900x900, 4 ms bei 300x300 auf M1.

Offen: Text (ueber gifts Glyphen), Stylesheets mit Klassen-Selektoren,
Masken, Muster, Gruppenopazitaet ueber eine eigene Ebene.

## 46. Login und Zahlung ohne WebView, QR-Codes

Anlass (02.11.2026): ein WebView ohne cgo fuer OAuth und Payment, auch fuer
Android, iOS, wasm, Desktop und Kiosk. Die Recherche (Bericht "WebView ohne
cgo fuer OAuth und Payment", nicht eingecheckt) kam zu: kein eingebettetes
WebView fuer Login und Zahlung. RFC 8252 verbietet es, Google blockt es
(`disallowed_useragent`), PayPal verbietet es, Stripe schickt iOS nach
Safari, Wallets laufen im Browser, nicht im WebView. Umgesetzt sind die
Stufen 1 und 2 von sechs.

- Paket `web`: Ergebnis statt Widget. `Open(ctx, Flow)` mit `Start(ctx,
  redirectURI)`, weil der Loopback-Port erst beim Start feststeht und das
  Backend eine Checkout-Session mit genau dieser URI anlegt. Getypte
  Callbacks (`Loopback`, `Scheme`, `HTTPS`) in Vorzugsreihenfolge; Provider
  registrieren sich beim Import, spaeter registrierte gehen vor.
  `Return.AuthCode` prueft state (konstante Zeit) und Fehlerantworten.
- Loopback nach RFC 8252: 127.0.0.1 (sonst ::1), freier Port; unter Unix
  nimmt `ListenConfig.Control` das SO_REUSEADDR zurueck, das Go setzt,
  unter Windows SO_EXCLUSIVEADDRUSE. Host-Pruefung gegen DNS-Rebinding,
  form_post (Sign in with Apple), Antwortseite oder 303 auf `Landing`,
  no-store und no-referrer. Browser: `open`, `ShellExecuteW` mit COM auf
  eigenem Thread, `xdg-open` (Exit 3 = kein Browser = ErrUnsupported; drei
  Sekunden warten, weil xdg-open manche Browser im Vordergrund startet).
- Ein Rueckweg ist keine Quittung: Zahlungsergebnis kommt per Webhook ans
  Backend; `Open` endet mit `context.Cause(ctx)`, damit die App den Ablauf
  beendet, sobald das Backend bezahlt meldet.
- Paket `ui/qr`: eigener Encoder (Modell 2, Version 1-40, L/M/Q/H, Masken nach
  den Strafregeln, ein Segment numerisch/alphanumerisch/Bytes). Bitgenau mit
  rsc.io/qr verglichen (alle Versionen und Stufen an der Kapazitaetsgrenze,
  alle Masken fuer drei Modi; nur lokal, keine Abhaengigkeit) und mit
  Chromiums BarcodeDetector dekodiert (18 von 19; Version 36/H liest
  Apples Detektor nicht, das Raster ist mit rsc.io/qr identisch). Die View
  rastet Module auf ganze Geraetepixel, schwarz auf weiss in beiden Themes.
- Paket `web/handoff`: `Device` (Device Flow aus x/oauth2, QR von
  verification_uri_complete, sonst verification_uri), `Login` (ganzer
  Ablauf mit Polling, Neustart, Ende beim Aushaengen), `Pay` (Zahlungslink,
  Zustand vom Backend), `Texts` fuer andere Sprachen. Neue Abhaengigkeit
  golang.org/x/oauth2 v0.36.0. Hinweis: x/oauth2 sendet eine fehlschlagende
  Token-Anfrage ein zweites Mal im anderen AuthStyle.

Offen (Stufen 3-6): Chromium unter labwc als Kiosk-Rueckfall fuer Entra,
ASWebAuthenticationSession ueber purego/objc, Host-Bruecke fuer Android/iOS
und wasm-Redirect, eingebettetes WebView (Windows zuerst). Der
Linux-Pfad (Socket-Optionen, xdg-open) ist kompiliert, aber noch nicht auf
einem Linux-Rechner gelaufen; der Pi war nicht erreichbar.

## 47. Tray und Menueleiste

Anlass (02.11.2026): ein Icon der Anwendung ausserhalb ihres Fensters, in
der Menueleiste von macOS, im Infobereich der Windows-Taskleiste und im
Statusbereich eines Linux-Panels, mit einem nativen Menue. Vorbild fuer
Aufbau, Fehlerbild und Logging ist `notify` (Abschnitt 43); ein System ohne
Tray tut nichts und meldet `ErrUnsupported`. Paket `tray`.

### Der gemeinsame Nenner

| Funktion | macOS | Windows | Linux (StatusNotifierItem) |
|---|---|---|---|
| Icon | NSStatusItem, Template-Bild | HICON, Shell_NotifyIconW | IconPixmap, ARGB32 |
| Tooltip | toolTip des Buttons | szTip, 127 UTF-16-Einheiten | Property ToolTip |
| Text neben dem Icon | title des Buttons | keiner | XAyatanaLabel, nur manche Panels |
| Menuetext | NSMenuItem | MENUITEMINFOW, `&` als Mnemonic | dbusmenu `label`, `_` als Mnemonic |
| Symbol im Eintrag | image (Template) | hbmpItem, 32-Bit-DIB | `icon-data` (PNG) |
| Trennstrich | separatorItem | MFT_SEPARATOR | `type` "separator" |
| deaktiviert | enabled | MFS_DISABLED | `enabled` false |
| Haken | state | MFS_CHECKED | `toggle-type` "checkmark" |
| Untermenues | submenu | hSubMenu | `children-display` "submenu" |
| Tastenkuerzel | keyEquivalent | nur als Text hinter einem Tab | nicht verlaesslich |
| Linksklick | oeffnet das Menue | NIN_SELECT, Bedeutung frei | Activate oder Menue (ItemIsMenu) |
| Farbe des Icons | das System, Template | die Anwendung, je Taskleiste | die Anwendung, Panel unbekannt |

`tray` verspricht alles bis auf die Tastenkuerzel, die es nur auf macOS
gibt, und den Linksklick mit eigener Bedeutung: ein Klick, links oder
rechts, oeffnet ueberall das Menue. Das Icon ist ein `ui.Symbol`, also eine
Maske; macOS faerbt sie selbst, fuer Windows und Linux faerbt `tray`.

### Text neben dem Icon (01.12.2026)

Anlass: Timelogiety zeigt die heute gebuchte Zeit neben seinem Icon.
`Config.Title` und `Tray.SetTitle` geben dem Icon einen kurzen Text, wo das
System Platz dafuer hat, und sind darum kein Versprechen fuer alle drei:

- macOS: `setTitle:` des Buttons mit `NSImageLeft`, ein Leerzeichen vor dem
  Text wie bei den Items des Systems; in der Farbe der Menueleiste. Ohne
  Titel wieder `NSImageOnly`. Geprueft in `TestMacOSMenuBar`.
- Linux: die Erweiterung von Canonicals AppIndicator, Properties
  `XAyatanaLabel` und `XAyatanaLabelGuide` und das Signal
  `XAyatanaNewLabel(ss)`. Die AppIndicator-Erweiterung von GNOME und die
  Indicator-Applets von Unity und MATE zeigen ihn, KDE Plasma, xfce4-panel
  und waybar nicht. Mit dem gefaelschten Bus geprueft, nicht auf einem
  echten Panel.
- Windows: der Infobereich hat keinen Platz fuer Text, der Titel wird nicht
  gezeigt. Eine Anwendung, deren Text ueberall zu sehen sein muss, schreibt
  ihn auch in den Tooltip.

Wie SetTooltip behaelt SetTitle das Menue, damit ein Titel, der jede Minute
weiterzaehlt, ein offenes Menue nicht taub macht.

### macOS: umgesetzt und geprueft (02.11.2026)

- `tray/platform_darwin.go`: NSStatusItem und NSMenu ueber purego/objc,
  dieselben Aufrufe wie ein AppKit-Programm. Ein Status-Item mit Menue
  oeffnet es bei jedem Klick, eine eigene Behandlung des Icons gibt es
  nicht.
- AppKit nur auf dem Haupt-Thread, der Ebitengine gehoert: update und
  remove bereiten in Go vor (Rastern, PNG), merken den gewuenschten Zustand
  und reichen eine Funktion per `dispatch_async_f` an die Main-Queue; nie
  `dispatch_sync`, weil Update im Single-Thread-Modus selbst auf dem
  Haupt-Thread laeuft. Mehrere Aenderungen vor dem naechsten Durchlauf
  werden zu einer. Genau ein purego-Callback fuer alle Trays.
- Ohne NSApplication erscheint ein Status-Item nie. Gefragt wird nicht beim
  Oeffnen, sondern bei jedem update ueber die globale Variable `NSApp`
  (per dlsym, ohne `sharedApplication`, das eine App erzeugen wuerde): ein
  Set vor `backend.Run` liefert `ErrUnsupported` und wird gezeigt, sobald
  die Run-Loop laeuft. Ein Kommandozeilenprogramm und ein Testbinary
  bekommen den Fehler. Kein Bundle, keine Signatur, anders als `notify`.
- Klicks: Ziel ist ein Objekt der registrierten Klasse `GiftTrayTarget`
  je Tray; der Tag eines Eintrags traegt ID und Generation, damit ein
  Klick in einem ersetzten Menue verworfen wird. Der Klick geht auf einer
  eigenen Goroutine an den portablen Teil, nie blockierend auf dem
  Haupt-Thread.
- Geprueft auf diesem Mac (macOS 27.2) mit
  `GIFT_TRAY_MACOS=1 go test ./tray/ -run MacOS -v`: der Test startet eine
  echte NSApplication (Accessory) auf dem Haupt-Thread, prueft Icon, Tooltip,
  Eintraege, Haken, deaktivierte Eintraege, Trennstriche, Untermenues und
  Template-Bilder am lebenden NSMenu und klickt ueber
  `performActionForItemAtIndex:`, das die Aktion genau wie ein Mausklick
  ausloest, bis in OnClick. `cmd/example-tray` startet und meldet
  "tray ready". Ein Klick mit der Maus auf das Icon im Test ist nicht
  automatisiert.

### Windows: umgesetzt, nicht geprueft (02.11.2026)

- `tray/platform_windows.go`: Shell_NotifyIconW mit NOTIFYICON_VERSION_4
  und ein Win32-Popup-Menue ueber syscall und handgeschriebene Strukturen,
  auf einem eigenen gesperrten Thread mit verstecktem Fenster und
  Message-Loop, damit ein offenes Menue keine Frames anhaelt. Linksklick
  (NIN_SELECT), Rechtsklick (WM_CONTEXTMENU) und Tastatur (NIN_KEYSELECT)
  oeffnen das Menue.
- Identitaet: eine aus der AppID abgeleitete GUID (UUID v5), unter der
  Windows die Wahl "immer anzeigen" merkt; ein benannter Mutex verhindert,
  dass zwei Prozesse dieselbe GUID benutzen. Windows bindet die GUID an den
  Pfad des Programms; ein anderer Pfad bekommt ein Icon ohne GUID, mit
  Logeintrag.
- Farbe des Icons: weiss, schwarz bei heller Taskleiste
  (`SystemUsesLightTheme`), neu bei `WM_SETTINGCHANGE` "ImmersiveColorSet".
  Nach einem Neustart des Explorers ("TaskbarCreated") wird das Icon neu
  angelegt; ein abgelehntes NIM_ADD wird mit wachsendem Abstand bis 30 s
  wiederholt.
- `tray/winlogic.go` ohne Build-Tag (GUID, Kuerzen des Tooltips ohne
  halbes Surrogat-Paar, `&` im Menuetext, Pixelformate, Wiederholungen)
  laeuft in jedem `go test`. `tray_windows_test.go` haelt Groessen und
  Offsets der Strukturen fuer 64 und 32 Bit fest.
- Nur mit `GOOS=windows` gebaut und gevettet, nie ausgefuehrt.
  `GIFT_TRAY_WINDOWS=1 go test ./tray/ -run WindowsTray -v` (mit
  `GIFT_TRAY_CLICK` fuer einen Klick von Hand) und `example-tray.exe` sind
  auf einem echten Windows 11 offen, ebenso Explorer-Neustart, helle
  Taskleiste und DPI.

### Linux: umgesetzt, gegen dbus-daemon geprueft (02.11.2026)

- `tray/sni.go` und `tray/dbusmenu.go`, ohne Build-Tag wie
  `notify/freedesktop.go`: ein StatusNotifierItem unter
  `org.kde.StatusNotifierItem-<pid>-<n>` (bei belegtem oder verbotenem
  Namen der eindeutige Name der Verbindung, wie libappindicator) mit einem
  `com.canonical.dbusmenu`-Menue, Version 3. `ItemIsMenu` ist true, damit
  auch der Linksklick das Menue oeffnet. IconPixmap in 16 bis 48 Pixeln,
  fast weisse Glyphe mit dunklem Rand, weil die Farbe des Panels nicht zu
  erfragen ist; Symbole im Menue mittelgrau als PNG.
- Ohne StatusNotifierWatcher ist das kein Fehler, sondern "noch nicht": das
  Item wird angelegt, einmal gewarnt (mit Hinweis auf die
  AppIndicator-Erweiterung) und bei NameOwnerChanged registriert. Das deckt
  ein Panel ab, das nach der Anwendung startet oder neu gestartet wird.
  GNOME ohne Erweiterung und ein Kiosk ohne Panel bleiben bei der Warnung.
  Ohne Session-Bus `ErrUnsupported`.
- Eine eigene Verbindung je Tray, nicht die von `notify`: der Busname
  gehoert der Verbindung, die ihn anfordert.
- Getestet auf dem Mac mit `go test ./tray/` gegen einen Bus im Test, der
  jede Nachricht durch das Wire-Format schickt (`sni_test.go`).
- Geprueft in einem Docker-Container gegen einen echten `dbus-daemon`
  (`dbus-run-session -- env GIFT_TRAY_DBUS=1 go test ./tray/ -run DBus -v`):
  die Anwendung startet vor dem Watcher, Watcher und Host spielt der Test
  auf eigenen Verbindungen, Registrierung, Properties, GetLayout, Klick
  auf Quit bis in OnClick. Ein echtes Panel (Plasma, GNOME mit
  Erweiterung, waybar) hat das Icon noch nicht gezeichnet.

### Entscheidungen

- Das Menue ist ein Wert: `Set` ersetzt es ganz, es gibt keine Handles auf
  einzelne Eintraege. Ein Haken wandert, indem die Anwendung die Liste neu
  baut und neu setzt, wie eine View neu gebaut wird. Ein Klick in einem
  ersetzten Menue wird verworfen (Generation), auch nach einem Set mit
  denselben Eintraegen, auf allen drei Systemen gleich (unter Linux neue
  IDs und LayoutUpdated); `SetIcon` und `SetTooltip` reichen das Menue des
  letzten Set unveraendert weiter (`sameMenu`, Identitaet des Slices),
  damit ein offenes Menue bei einem tickenden Tooltip nicht taub wird.
- `Set` lehnt ein Menue ohne einen Eintrag ausser Trennstrichen ab: ein
  Klick auf das Icon oeffnete sonst nichts, und was dann geschieht, waere
  je System verschieden.
- "Noch nicht bereit" meldet nur macOS vor der Run-Loop als
  `ErrUnsupported`. Windows ohne Taskleiste und Linux ohne Watcher liefern
  nil und loggen das einmal selbst: beides ist auf der Goroutine des
  Aufrufers nicht ohne Rundreise zum System zu erfahren.
- Kein `Close`: ein Tray lebt so lange wie der Prozess (Windows: Thread,
  Fenster, Mutex; Linux: Verbindung und zwei Goroutinen). Eines je Icon,
  einmal beim Start; so steht es in der Paketdokumentation.
- Jeder Peer am Session-Bus kann das Item und sein Menue aufrufen. Darum:
  eine Nachricht, die sich nicht dekodieren laesst (etwa mit UNIX_FD),
  wird von `internal/dbus` uebersprungen und mit InvalidArgs beantwortet,
  statt die Verbindung zu beenden; Tray und notify dekodieren hoechstens
  1 MiB je Nachricht (`SetReceiveLimit`); GetGroupProperties beantwortet
  jede ID einmal, hoechstens 64 Property-Namen; EventGroup nimmt hoechstens
  `MaxItems`+1 Ereignisse und reicht einen Klick weiter; Klicks laufen
  ueber eine kleine Warteschlange statt je eine Goroutine; NameOwnerChanged
  zaehlt nur vom Bus selbst (Sender `org.freedesktop.DBus`), und der
  Signal-Handler steht vor AddMatch, damit ein Watcher, der waehrend des
  Anlegens erscheint, nicht verloren geht.
- Als Icon nur `ui.Symbol`, keine Bilddatei und keine Farbe: eine Maske
  passt auf jede Leiste, macOS braucht ohnehin ein Template-Bild, und
  Linux-Panels faerben Pixmaps nicht. Dafuer `ui.Symbol.Rasterize`, das die
  Maske ausserhalb des Frames in Geraetepixeln liefert.
- Der Linksklick oeffnet ueberall das Menue. Eine eigene Aktion fuer den
  Linksklick gibt es auf macOS nur ohne Menue und unter Linux nur, wenn der
  Host Activate ruft; ein Versprechen darauf waere auf einem der Systeme
  falsch.
- Untermenues bis `MaxDepth` 4 (oberste Ebene und drei darunter), hoechstens
  `MaxItems` 1024 Eintraege, Titel bis 256 Bytes. Ein laengeres Menue gehoert
  ins Fenster.
- `internal/dbus` ist von `notify` abgespalten und um die Serverseite
  erweitert: ein Panel ruft die Anwendung an, um Icon und Menue zu lesen
  und Klicks zu melden. Intern, weil seine API von seinen zwei Nutzern
  geformt ist; weiterhin kein godbus.
- Kein Tray-Ersatz fuer Benachrichtigungen (Sprechblase `NIF_INFO`), keine
  Badges, keine Radiogruppen, keine Tastenkuerzel.

## 47. DisclosureGroup und Akkordeon

Anlass (02.11.2026): SwiftUIs DisclosureGroup fehlte, ebenso ein Akkordeon.

- `ui.DisclosureGroup(title, content...)`: das Label ist eine `ui.Row`
  (Icon, Subtitle, Value, Leading durchgereicht), damit die Gruppe in
  `List` und `Card` wie eine Zeile wirkt, mit deren Hover, Druck, Fokus und
  Tastatur. Der Chevron (gemalt wie im Kalender, kein Icon-Paket in ui)
  zeigt geschlossen nach rechts und dreht sich beim Oeffnen nach unten, in
  Akzentfarbe wie in SwiftUI unter iOS.
- Ohne `Expanded` merkt sich die Gruppe den Zustand selbst (Start zu), mit
  `Expanded(open, onChange)` gehoert er der App, wie isExpanded.
- Animation 220 ms (Smoothstep) als behaltener Zustand mit gifts Uhr: die
  Inhaltsebene clippt Malen und Eingabe auf die sichtbare Hoehe und laeuft
  ueber `After` plus Timer-Ereignis, nicht ueber RequestLayout, damit
  `Settle` bei stehender Uhr endet. Kein Build pro Frame.
- Inhalt wie in SwiftUI erst beim Oeffnen gebaut und nach dem Schliessen
  aus dem Baum genommen (`RequestBuild` am Ende der Bewegung): eine
  geschlossene Gruppe kostet nur ihr Label, Zustand im Inhalt beginnt neu.
  Einzug standardmaessig bis zum Titel (mit Icon: Icon plus Abstand).
- `ui.Accordion(groups...)`: eine `List`, in der hoechstens eine Gruppe
  offen ist; ohne `Open` mit eigenem Zustand, mit `Open(i, onChange)` der
  App. SwiftUI hat kein Akkordeon, man baut es aus geteiltem isExpanded.

Offen: die Liste blendet Trennlinien um eine gedrueckte Gruppenzeile nicht
aus, weil sie nur ihre direkten Kinder fragt.

## 48. Native Dateidialoge

Status: umgesetzt (05.11.2026), M0 bis M6. Der Entwurf unten bleibt als
Beschreibung stehen; was davon abweicht und was geprueft ist, steht unter
"Stand der Umsetzung".

Anlass (05.11.2026): `ui/filepicker` (Abschnitt 24) ist bewusst kein
Systemdialog, damit er im Kiosk ohne Desktop und unter gifttest
funktioniert. Laeuft eine gift-Anwendung aber unter macOS, Windows, KDE
oder GNOME, soll sie *zusaetzlich* den Dialog des Systems oeffnen koennen,
mit einem Aufruf, der dem des In-App-Pickers so aehnlich ist, dass die
Anwendung waehlen oder beides kombinieren kann. Andere Umgebungen werden
nicht beruecksichtigt: dort tut die neue Komponente nichts, wie `notify`
und `tray` (Abschnitte 43 und 47). Paket `filedialog`.

### Stand der Umsetzung (05.11.2026)

- Kern (M0): `filedialog.go`, `opener.go`, `request.go`, `present.go`, wie
  unten beschrieben. Geprueft mit einem falschen System und gifttest, auch
  mit `-race`. Abweichung: `relToRoot` loest Symlinks ueber den laengsten
  existierenden Praefix auf, nicht nur ueber den Ordner bei Save, weil
  `/var` und `/private/var` auf macOS sonst auch bei Open auseinanderfallen.
  Eine sofortige Antwort (nicht verfuegbar, `ErrBusy`) laeuft ebenfalls
  ueber eine Anfrage, damit das zurueckgegebene cancel sie verwirft; der
  Fallback-Weg loggt den Grund wie `Open` einmal auf Error.
- GNOME und KDE (M1, M2, M6): `portal.go`, `platform_linux.go`,
  `x11parent_linux.go`. Geprueft in Docker (golang:1.27-trixie,
  linux/arm64) gegen einen echten dbus-daemon mit einem falschen Portal:
  Open, OpenMulti, Directory, Save, Abbruch, Close, Version 2, kein Portal;
  das Elternfenster mit Xvfb, wobei der Test den Fenstermanager spielt.
  Abweichungen: Empfangsgrenze 16 MiB statt 1 MiB (eine OpenMulti-Antwort
  ueber viele Dateien darf nicht verloren gehen, sonst bliebe der Dialog
  belegt); das Portal beobachtet seinen Namen, ein Portal, das waehrend
  eines offenen Dialogs verschwindet, beendet ihn mit onCancel; ein Close,
  nachdem die Zustellung einer Antwort schon begonnen hat, ist nicht final.
  X-Fehler beim Suchen des Fensters (BadWindow) faengt ein Haken an der
  eigenen Verbindung (`XESetError`), nicht der prozessweite Handler, den
  GLFW und `clipboard` setzen. Offen (Nutzer): ein echtes GNOME und KDE
  Plasma 6, ob die Backends das Elternfenster annehmen, ob KDE beim
  Speichern eine Endung anhaengt.
- macOS (M3): `platform_darwin.go`. Geprueft mit
  `GIFT_FILEDIALOG_MACOS=1 go test ./filedialog/ -run MacOS -v`: jeder
  Modus oeffnet als freies Panel und endet per close mit Cancel; Save
  liefert den Pfad. `[NSSavePanel ok:]` ist auf diesem macOS nicht
  implementiert (Remote-View), der Test bestaetigt Save darum ueber das
  private `completeWithReturnCode:url:urls:`, nur im Test. Pfade kommen ueber
  `fileSystemRepresentation`. Am 06.11.2026 auch mit
  `GIFT_FILEDIALOG_SELFTEST=1 go run ./cmd/example-filedialog` geprueft:
  jedes Panel erscheint als Sheet am GLFW-Fenster (Debug-Log "showing the
  panel as a sheet"), die Anwendung laeuft mit 60 bis 61 Updates je Sekunde
  weiter, und keines antwortet vor oder nach dem Schliessen aus dem Code.
  Das freie Panel als Ausweichweg ist damit nicht noetig. Offen (Nutzer):
  echte Auswahl, Escape, Nachfrage vor dem Ueberschreiben, Fokus nach dem
  Sheet.
- Windows (M4): `platform_windows.go`, `winlogic.go`. Nur gebaut, gevettet
  (amd64, arm64, 386) und die reine Logik auf dem Mac getestet, nie
  ausgefuehrt. Abweichungen: Konstanten klein geschrieben (`fosPickFolders`),
  damit nichts aus einer Datei ohne Tag exportiert wird; close schickt
  IDCANCEL alle 50 ms an jedes sichtbare `#32770`-Fenster des Threads, bis
  Show zurueckkehrt, damit auch eine Nachfrage vor dem Ueberschreiben
  geschlossen wird; Filter heissen "Name (*.jpg;*.png)". Offen (Nutzer):
  `GIFT_FILEDIALOG_WINDOWS=1 go test ./filedialog/ -run Windows -v` und das
  Beispiel auf Windows 11.
- M5: `cmd/example-filedialog` (nativ, In-App, nativ sonst In-App; Selbsttest),
  Kitchen-Sink-Seite "File dialog", Doku-Seite
  `concepts/file-dialogs.md`, README, Absatz in `ui/filepicker`,
  `filedialog` in `docs/apigen`. Eine Beispielseite unter `examples/` gibt
  es nicht, wie fuer `example-tray` und `example-notify`: sie braeuchte
  Screenshots eines nativen Fensters.

### Der gemeinsame Nenner

| Funktion | macOS | Windows | GNOME / KDE (Portal) |
|---|---|---|---|
| Mechanik | NSOpenPanel/NSSavePanel, purego/objc | IFileOpenDialog/IFileSaveDialog, COM von Hand | `org.freedesktop.portal.FileChooser` ueber `internal/dbus` |
| Eine Datei, mehrere, Ordner, Speichern | ja | ja | ja; Ordner erst ab Version 3 |
| Titel | `message` (der Titel wird seit macOS 11 nicht gezeigt) | SetTitle | `title`-Argument |
| Startordner | `directoryURL` | SetFolder | `current_folder` (SaveFile immer, OpenFile ab Version 4) |
| Endungsfilter | UTType, Filter nach Konformitaet (`.jpg` laesst auch `.jpeg` zu) | `*.jpg;*.png` | Glob `*.[jJ][pP][gG]` |
| Vorgeschlagener Name | `nameFieldStringValue` | SetFileName | `current_name` |
| Nachfrage vor Ueberschreiben | das System | `FOS_OVERWRITEPROMPT` | das Portal |
| Haengt beim Speichern eine Endung an | ja, die bevorzugte des ersten Typs (`.jpg` -> `.jpeg`) | ja (`SetDefaultExtension`) | nein (GNOME), KDE offen |
| Am Fenster haengend | Sheet am gift-Fenster | Owner-HWND, Fenster gesperrt | `x11:<XID>`, wenn das Fenster gefunden wird (M6) |
| Schliessen aus dem Code | `cancel:` | `WM_COMMAND IDCANCEL` an den Dialog | `Request.Close` |
| Versteckte Dateien, eigener Filter, Wurzel-Sperre | nein | nein | nein |

`filedialog` verspricht Modi, Titel, Startordner, eine Filtergruppe aus
Endungen, den vorgeschlagenen Namen und die Nachfrage vor dem
Ueberschreiben. Nicht versprochen und in der Paketdoku aufgefuehrt:
`Filter(fs.DirEntry)`, `ShowHidden`, `RootLabel`, mehrere Filtergruppen
oder "Alle Dateien", Einsperren in eine Wurzel, das (Nicht-)Anhaengen einer
Endung beim Speichern, headless Tests des echten Dialogs.

### Paket und Dateien

Neues Top-Level-Paket `filedialog/` neben `notify/` und `tray/`: es spricht
mit dem Betriebssystem, liegt darum ueber `ui`, und nichts in gift
importiert es. `ui/filepicker` bleibt bis auf einen Doku-Absatz unveraendert
(es darf nicht von OS-Code abhaengen). `filedialog` importiert `gift`, `ui`
und `ui/filepicker` (nur fuer den Typ `Mode`), wie `tray` `ui` fuer
`ui.Symbol` importiert. Keine neue Abhaengigkeit in go.mod.

```text
filedialog/
  doc.go                     Paketdoku (Englisch)
  filedialog.go              Mode, Dialog, New, Methoden von Dialog, Open, Available, ErrUnsupported, ErrBusy
  present.go                 PresentView, Present, Fallback
  request.go                 request, Validierung, Endungen, Root-Umrechnung
  opener.go                  opener (lazy open, Belegung, Logging), std
  portal.go                  Portal-Protokoll ueber ein portalBus-Interface
  winlogic.go                FOS-Flags, Filter-Strings, GUIDs, HRESULTs (ohne Tag)
  platform_darwin.go         //go:build darwin && !ios
  platform_windows.go        //go:build windows
  platform_linux.go          //go:build linux && !android
  platform_unsupported.go    //go:build (!linux && !darwin && !windows) || android || ios
  filedialog_test.go  present_test.go  portal_test.go  winlogic_test.go
  platform_darwin_test.go    //go:build darwin && !ios, GIFT_FILEDIALOG_MACOS=1
  platform_windows_test.go   //go:build windows, GIFT_FILEDIALOG_WINDOWS=1
  platform_linux_test.go     //go:build linux && !android, GIFT_FILEDIALOG_DBUS=1 / _PORTAL=1
```

Regel: jeder exportierte Bezeichner steht in einer Datei ohne Build-Tag,
getaggte Dateien deklarieren nur Unexportiertes. `docs/apigen` ueberspringt
Dateien mit positivem Build-Constraint (`constrained`,
`docs/apigen/main.go:142-185`); Exportiertes dort fehlte in der Doku. Echt-System-Tests sind per
Umgebungsvariable gesperrt, nicht per Tag, damit sie im Cross-Vet
mitkompilieren (wie `notify_linux_test.go:21-23`).

### API

```go
package filedialog

var ErrUnsupported = errors.New("gift/filedialog: no native file dialog here")
var ErrBusy = errors.New("gift/filedialog: a native file dialog is already open")

// Mode ist der Typ des In-App-Pickers: eine Variable speist beide.
type Mode = filepicker.Mode
const (
    Open      = filepicker.Open
    OpenMulti = filepicker.OpenMulti
    Directory = filepicker.Directory
    Save      = filepicker.Save
)

type Dialog struct{ /* unexportiert, Value-Receiver */ }

func New(onPick func(paths []string), onCancel func()) Dialog // panic bei nil onPick
func (d Dialog) Mode(m Mode) Dialog              // panic bei m > Save
func (d Dialog) Title(s string) Dialog           // Default "Open", "Choose a folder", "Save"
func (d Dialog) Start(dir string) Dialog         // OS-Ordner; ignoriert (Debug-Log), wenn kein Ordner
func (d Dialog) Root(dir string) Dialog          // Ergebnisse als fs.FS-Pfade relativ zu dir; Start-Default
func (d Dialog) Extensions(exts ...string) Dialog // Normalisierung wie filepicker
func (d Dialog) FilterName(s string) Dialog      // Default "Supported files"
func (d Dialog) SuggestedName(s string) Dialog   // nur Save
func (d Dialog) Logger(l *slog.Logger) Dialog    // nil: still (Abschnitt 15, nie slog.Default)

// Open zeigt den Dialog imperativ und kehrt sofort zurueck; die Antwort
// kommt ueber post auf die UI-Goroutine (gift.App.Post oder Token.Post).
// cancel ist nie nil (bei err != nil eine leere Funktion), idempotent und
// darf schon gerufen werden, bevor das System den Dialog zeigt. Mit nil
// post: eine Warn-Meldung, kein Dialog, kein Callback, ErrUnsupported.
func (d Dialog) Open(post func(func())) (cancel func(), err error)

// Available: ohne Blockieren und ohne Rundreise zum System; false nach
// einem dauerhaften Fehlschlag fuer den Rest des Prozesses.
func Available() bool

// Darstellung in der Form von ui.Sheet.
type PresentView struct{ /* unexportiert */ }
func Present(content gift.View, dialog Dialog) PresentView // panic bei nil content
func (p PresentView) Presented(b bool) PresentView   // Default true, wie SheetView
func (p PresentView) Fallback(v gift.View) PresentView // In-App-Ersatz, wenn nativ nicht geht
func (p PresentView) FallbackHeight(f float32) PresentView
func (p PresentView) Key(s string) PresentView
func (p PresentView) Flex(f float32) PresentView
// ViewType "filedialog.Present"
```

Wahlfreiheit der Anwendung, mit demselben `pick`:

```go
// In-App
picker := filepicker.New(os.DirFS(root), pick, cancel).Mode(mode).Extensions(".jpg", ".png")
return ui.Sheet(screen, picker).Presented(ctx.Read(picking)).OnDismiss(cancel)

// Nativ
dlg := filedialog.New(pick, cancel).Mode(mode).Extensions(".jpg", ".png").Root(root)
return filedialog.Present(screen, dlg).Presented(ctx.Read(picking))

// Nativ, sonst In-App
return filedialog.Present(screen, dlg).Fallback(picker).Presented(ctx.Read(picking))
```

Vertrag der Callbacks wie bei filepicker (`picker.go:82-84`): beide auf der
UI-Goroutine; `onPick` bekommt genau einen Pfad ausser in `OpenMulti`, nie
eine leere Liste; in `Save` wird nichts geschrieben; die Anwendung schliesst
`presented` selbst aus beiden Callbacks. Ohne `Root` sind die Pfade absolute
OS-Pfade, mit `Root(dir)` fs.FS-Pfade relativ zu `dir`, genau wie
`filepicker.New(os.DirFS(dir), ...)` sie liefert.

### Was "tut nichts" heisst

Auf einem System ohne nativen Dialog (andere Linux-Desktops, kein
Session-Bus, Kiosk, BSD, Android, iOS, wasm) oder wenn der Dialog nicht
erreichbar ist:

- es erscheint nichts, `onPick` wird nie gerufen;
- `onCancel` wird ueber post gerufen, als negative Antwort, wie
  `notify.Authorize` mit `done(false)` antwortet (`notify/notify.go:326-346`).
  Ohne diesen Aufruf bliebe `presented` der Anwendung auf true stehen, und
  ihr Knopf taete nichts mehr. Mit nil `onCancel` oder nil post geschieht
  gar nichts (nil post: eine Warn-Meldung, wie `notify.go:289-297`). Das
  steht so in der Doku von `New` und in doc.go;
- mit `Fallback` wird stattdessen der Ersatz im Sheet gezeigt, schon beim
  ersten Versuch, und `onCancel` wird *nicht* gerufen;
- der Grund wird einmal je Prozess auf Error geloggt, und zwar auf dem
  ersten `Open` mit Logger (der Logger gehoert dem Dialog, die Plattform dem
  Prozess); spaetere Versuche auf Debug;
- `Available()` liefert false; `Open` liefert `ErrUnsupported` synchron nur,
  wenn das schon bekannt ist (`GIFT_KIOSK` gesetzt, `platformAvailable()`
  false oder ein frueherer dauerhafter Fehlschlag), sonst nil und die
  Antwort kommt asynchron.

Dauerhaft ist: dlopen/Klassen fehlen (macOS), CoCreateInstance schlaegt fehl
(Windows), kein Portal oder Desktop (Linux). Nicht dauerhaft, also
`Available()` bleibt true: noch keine NSApplication (macOS vor der
Run-Loop) und `Directory` auf einem Portal unter Version 3 (Open, OpenMulti
und Save gehen dort weiter). Beides beantwortet nur diese eine Anfrage mit
Fallback oder `onCancel`.

### Gemeinsamer Kern (`opener.go`, `request.go`)

```go
type request struct {
    mode       Mode
    title, filterName, suggested string // Defaults gesetzt, strings.ToValidUTF8
    start      string   // absolut, Clean; "" wenn nicht gesetzt oder kein Ordner (os.Stat)
    exts       []string // ".jpg"
}
type result struct{ paths []string; cancelled bool; err error }

type platform interface {
    // open zeigt den Dialog und kehrt sofort zurueck. done genau einmal, auf
    // beliebiger Goroutine, nie blockierend auf dem macOS-Haupt-Thread.
    // close ist best effort und idempotent; final meldet, ob nach close
    // garantiert kein done mehr kommt (Portal: ja; macOS, Windows: nein).
    open(r request, done func(result)) (close func() (final bool), err error)
}

type openConfig struct {
    log    *slog.Logger         // Logger des ersten Open; nur fuer Debug beim Oeffnen
    getenv func(string) string  // os.Getenv; im Test ersetzt
}

type opener struct {
    once   sync.Once
    p      platform
    failed atomic.Pointer[error] // dauerhafter Fehlschlag, gelesen ohne once
    logged atomic.Bool           // Fehlschlag schon auf Error geloggt
    mu     sync.Mutex            // schuetzt cur und owner
    cur    uint64                // Generation der letzten Anfrage
    owner  uint64                // Generation, die den Dialog belegt; 0 = frei
    open   func(openConfig) (platform, error)
    avail  func() bool
    getenv func(string) string
}
var std = newOpener(openPlatform, platformAvailable, os.Getenv)

func (o *opener) available() bool // GIFT_KIOSK leer && avail() && failed == nil
```

- `Dialog` hat ein unexportiertes Feld `op *opener` (nil = `std`) und den
  Test-Hook `withOpener`. Tests fassen `std` nie an, pruefen
  `(*opener).available()` statt `Available()` und laufen nicht mit
  `t.Parallel` auf einem geteilten opener.
- `Available()` = `std.available()`. `GIFT_KIOSK` als Konstante kopiert, mit
  Verweis auf `kiosk/system/install.go:25`, ohne Import. `Open` und
  PresentView fragen immer `d.opener().available()`.
- `Open`: (1) nil post: Warn, `ErrUnsupported`. (2) request bauen und
  validieren: `start` absolut machen und nur behalten, wenn `os.Stat` einen
  Ordner meldet (sonst Debug); `suggested` ohne `/` und `\`, sonst "" mit
  Warn; Titel und Name durch `strings.ToValidUTF8(..., "\uFFFD")`.
  (3) `!available()`: onCancel posten, `ErrUnsupported`. (4) Belegen: unter
  `mu` mit `owner != 0` -> onCancel posten, `ErrBusy` (der offene Dialog
  bleibt; mit Fallback ebenso onCancel, nicht der Fallback, weil schon ein
  nativer Dialog offen ist); sonst `cur++`, `owner = cur`, gen merken.
  (5) Goroutine starten: `once.Do(openPlatform)`; Fehlschlag -> `failed`
  setzen, loggen, freigeben, onCancel (oder Fallback). Sonst, falls
  `cancel` schon gerufen wurde, nicht oeffnen und freigeben; sonst
  `p.open`; Fehler -> loggen, freigeben, onCancel; danach `close` unter
  einem kleinen Mutex der Anfrage ablegen und, falls `cancel` inzwischen
  gerufen wurde, sofort `close` rufen. `Open` kehrt nach (4) zurueck.
- Freigeben heisst: unter `mu`, nur wenn `owner == gen`, `owner = 0`; genau
  einmal je Anfrage (sync.Once der Anfrage). Freigegeben wird bei `done`
  (auch einem verworfenen `done` nach `close`), bei einem `close` mit
  `final == true` und bei jedem Fehler in der Goroutine. Eine Response, die
  nach einem finalen `close` noch im Kanal liegt, gibt daher nichts frei,
  was einer spaeteren Anfrage gehoert.
- `cancel` (aus `Open`): setzt das Abbruch-Flag der Anfrage, ruft `close`,
  wenn es schon da ist, und unterdrueckt jeden spaeteren Callback.
- Schnelles Wiederoeffnen: auf macOS und Windows (`final == false`) kommt
  das verworfene `done` erst, wenn das System den Abbruch gemeldet hat;
  wer vorher erneut oeffnet, bekommt `ErrBusy` und onCancel. Das steht in
  doc.go.
- `done` wandelt um: Fehler -> Error-Log, onCancel; cancelled -> onCancel;
  leere Liste -> Protokollfehler, onCancel; mehrere Pfade ausserhalb von
  `OpenMulti` -> nur der erste, Warn; dann Root-Umrechnung; dann onPick.
- Logging des dauerhaften Fehlschlags: einmal je Prozess auf Error, auf dem
  ersten `Open`, das einen Logger hat (`logged` per CompareAndSwap), sonst
  Debug auf dem eigenen Logger.
- Root-Umrechnung: `EvalSymlinks` auf die Wurzel und auf das Ergebnis, bei
  Save auf `filepath.Dir(p)` plus `filepath.Base(p)` (das Ziel existiert
  meist nicht); schlaegt das fehl, `filepath.Clean`. Dann `filepath.Rel`,
  `filepath.ToSlash`, `fs.ValidPath`. Ausserhalb der Wurzel (`..`) wird die
  ganze Antwort mit Warn zu onCancel. Die Wurzel selbst ist `"."`.
- Endungen: `normalizeExts` aus `ui/filepicker/model.go:139-152` kopiert
  (dort unexportiert), Kommentar mit Quelle, gleiche Tabellentests.

### PresentView (`present.go`)

- `Build` = `ui.ZStack(gift.Component("filedialog", p.body)).Key(p.key).Flex(p.flex).Build(bc)`.
  Alles, was Zustand braucht, liegt in `body`, denn `Build` hat nur den
  `BuildContext` und kommt an keinen State.
- In `body`: ein Zeiger-Slot nach `picker.go:228-238`
  (`st := ctx.State("session", (*session)(nil))`, bei nil anlegen und
  `st.Set`) mit `session{ wasPresented bool; gen uint64; cancel func() }`,
  dazu `fb := ctx.State("fallback", false)` als echter State, damit ein
  Wechsel einen Build ausloest; gelesen mit `ctx.Read(fb)`.
- `body` liefert immer dieselbe Form, damit der Inhalt seinen Zustand
  behaelt: `ui.Sheet(content, child).Presented(presented && ctx.Read(fb)).OnDismiss(onCancel)`,
  `.Height(h)` nur wenn `FallbackHeight` gesetzt wurde (`FallbackHeight`
  prueft wie `ui/sheet.go:154-160` auf (0, 1] und panikt sonst). `child`
  ist nil ohne Fallback (die Form haengt dann nur an der statischen Wahl der
  Anwendung), sonst der Fallback, solange `fb` true ist, und `ui.ZStack()`
  sonst, damit ein verborgener Picker nicht schon Ordner liest.
- Geoeffnet wird nur an der Flanke false -> true (`presented && !wasPresented`):
  ein nil `onCancel` oder eine Anwendung, die `presented` nicht
  zuruecksetzt, darf keine Oeffnungsschleife ausloesen. `gen++`.
  Mit Fallback und `!d.opener().available()` direkt `fb.Set(true)`.
  Sonst `tok := ctx.Request()` und ein internes `open(tok.Post, onUnsupported)`;
  ohne Fallback ist `onUnsupported` onCancel, mit Fallback ein Closure,
  das ueber `tok.Post` auf der UI-Goroutine `fb.Set(true)` setzt, aber nur,
  wenn `gen` noch die eigene ist und `presented` noch gilt. Ein spaetes
  Ergebnis nach `Presented(false)` aendert so nichts.
- Flanke true -> false: `cancel()` (ohne Callback), `fb.Set(false)`, `gen++`.
- `ctx.OnUnmount` ruft `cancel()`.

### macOS (`platform_darwin.go`)

- purego: Foundation, AppKit, UniformTypeIdentifiers, libSystem
  (`_dispatch_main_q`, `dispatch_async_f`, `memmove`) und das Symbol `NSApp`
  (wie `tray/platform_darwin.go:290-294`). Die Haupt-Queue-Helfer
  `hasApp/async/run/pool` werden aus `tray/platform_darwin.go:359-410`
  kopiert, mit Herkunftskommentar; tray bleibt unberuehrt. Genau ein
  `purego.NewCallback`.
- Klassen einmal per `objc.GetClass`: NSOpenPanel, NSSavePanel, NSURL,
  NSString, NSMutableArray, UTType, NSAutoreleasePool. Selektoren einmal in
  einer `macSel`-Struktur: `alloc`, `init`, `drain`,
  `stringWithUTF8String:`, `openPanel`, `savePanel`,
  `setCanChooseFiles:`, `setCanChooseDirectories:`,
  `setAllowsMultipleSelection:`, `setCanCreateDirectories:`, `setMessage:`,
  `setTitle:`, `setPrompt:`, `setDirectoryURL:`, `setNameFieldStringValue:`,
  `setAllowedContentTypes:`, `setAllowsOtherFileTypes:`,
  `typeWithFilenameExtension:`,
  `fileURLWithFileSystemRepresentation:isDirectory:relativeToURL:`,
  `arrayWithCapacity:`, `addObject:`, `URLs`, `URL`, `path`, `count`,
  `objectAtIndex:`, `keyWindow`, `mainWindow`,
  `activateIgnoringOtherApps:`,
  `beginSheetModalForWindow:completionHandler:`,
  `beginWithCompletionHandler:`, `cancel:`, `retain`, `release`.
- `open`: ohne `hasApp()` -> nicht dauerhafter `ErrUnsupported` ("no
  NSApplication yet"). Sonst `async` auf den Haupt-Thread, im Autorelease-Pool:
  Panel je Modus anlegen (Open/OpenMulti/Directory: NSOpenPanel mit
  passenden Flags, Directory mit `canCreateDirectories`; Save: NSSavePanel,
  `canCreateDirectories`, Name); `title` und `message` = Titel, `prompt` =
  "Open"/"Open"/"Choose"/"Save"; Startordner per
  `fileURLWithFileSystemRepresentation:` (auch Nicht-UTF-8); Endungen ohne
  Punkt ueber `typeWithFilenameExtension:`, nil wird uebersprungen (Debug),
  ein leeres Array wird nicht gesetzt, nicht in Directory; in Save
  zusaetzlich `setAllowsOtherFileTypes:YES`. `[panel retain]`.
- Block `objc.NewBlock(func(_ objc.Block, resp int))` (NSModalResponse ist
  NSInteger, OK 1, Cancel 0; naechstes Vorbild mit Skalar-Argument ist
  `notify/platform_darwin.go:398`): OK liest `URLs` bzw. `URL`, dann
  `path`; die Anfrage merkt `finished = true` (nur auf dem Haupt-Thread
  gelesen und geschrieben); `go done(...)`; `[panel release]`.
  `block.Release()` direkt nach dem `begin...`-Aufruf, AppKit kopiert den
  Block.
- Fenster: `[NSApp keyWindow]`, sonst `mainWindow`; mit Fenster
  `beginSheetModalForWindow:completionHandler:`, sonst
  `activateIgnoringOtherApps:YES` und `beginWithCompletionHandler:`. Nie
  `runModal` (eine verschachtelte Modal-Schleife auf dem Haupt-Thread haelt
  Ebitengines Main-Thread-Queue und damit Update/Draw an), nie
  `dispatch_sync` (Abschnitt 47).
- `close`: `async(func(){ if !finished { [panel cancel:nil] } })`, damit
  nie ein freigegebenes Panel angesprochen wird; final = false (der Block
  kommt mit Cancel, wird verworfen und gibt frei).
- `platformAvailable()` true; kein Bundle noetig. Sandbox ohne
  `com.apple.security.files.user-selected.*`: das Panel schlaegt fehl, Log,
  onCancel; dokumentiert.
- Risiko: GLFWs NSWindow-Unterklasse und Sheets. Zeigt M3, dass Fokus oder
  Rendering leiden, wird immer `beginWithCompletionHandler:` benutzt und das
  hier festgehalten.

### Windows (`platform_windows.go`, `winlogic.go`)

- Prozeduren: ole32 `CoCreateInstance` (nicht in x/sys, per
  `NewLazySystemDLL`), `windows.CoInitializeEx`, `CoUninitialize`,
  `CoTaskMemFree`; shell32 `SHCreateItemFromParsingName`; user32
  `EnumThreadWindows`, `GetClassNameW`, `IsWindowVisible`, `PostMessageW`,
  `GetWindowThreadProcessId`, `GetWindow`, dazu `windows.EnumWindows`.
- GUIDs: in `winlogic.go` (ohne Tag, x/sys/windows gibt es dort nicht) als
  Strings; in `platform_windows.go` umgewandelt ueber ein kopiertes
  `mustGUID` mit seiner Abhaengigkeit `guidOf`
  (`notify/platform_windows.go:89-96`, `:368-376`):
  CLSID_FileOpenDialog `{DC1C5A9C-E88A-4DDE-A5A1-60F82A20AEF7}`,
  CLSID_FileSaveDialog `{C0B4E2F3-BA21-4773-8DBA-335EC946EB8B}`,
  IID_IFileOpenDialog `{D57C7288-D4AD-4768-BE02-9D969532D960}`,
  IID_IFileSaveDialog `{84BCCD23-5FDE-4CDB-AEA4-AF64B83D78AB}`,
  IID_IShellItem `{43826D1E-E718-42EE-BC55-A1E261C37BFE}`.
- Vtable-Slots (je mit Kommentar Interface/Methode, gegen windows-rs
  geprueft): IUnknown 0-2; IModalWindow 3 Show; IFileDialog 4 SetFileTypes,
  9 SetOptions, 10 GetOptions, 12 SetFolder, 15 SetFileName, 17 SetTitle,
  18 SetOkButtonLabel, 20 GetResult, 22 SetDefaultExtension, 23 Close;
  IFileOpenDialog 27 GetResults; IShellItem 5 GetDisplayName;
  IShellItemArray 7 GetCount, 8 GetItemAt. Aufruf ueber `vcall` wie
  `notify/platform_windows.go:153`.
- `winlogic.go` (ohne Tag, auf dem Mac getestet): `FOS_OVERWRITEPROMPT 0x2`,
  `FOS_NOCHANGEDIR 0x8`, `FOS_PICKFOLDERS 0x20`, `FOS_FORCEFILESYSTEM 0x40`,
  `FOS_ALLOWMULTISELECT 0x200`, `FOS_PATHMUSTEXIST 0x800`,
  `FOS_FILEMUSTEXIST 0x1000`, `SIGDN_FILESYSPATH 0x80058000`,
  `hrCancelled 0x800704C7`, `sFalse 1`, `rpcEChangedMode 0x80010106`;
  `fosFor(m, base)`, `filterSpec(name, exts) (label, pattern)` ->
  `"*.jpg;*.png"`, `defaultExtension(exts)`, `hresult(r uintptr) uint32`
  (auf 32 Bit gekuerzt, auch fuer 386).
- Ablauf je `open`: neue Goroutine, `runtime.LockOSThread()` ohne Unlock (der
  Thread endet mit seinem Apartment), `CoInitializeEx(APARTMENTTHREADED|DISABLE_OLE1DDE)`
  mit `S_FALSE` als Erfolg und `RPC_E_CHANGED_MODE` als Fehler, defer
  `CoUninitialize` (lockeres Vorbild `web/browser_windows.go:16-35`, das
  entsperrt und S_FALSE nicht behandelt; hier bewusst anders). Thread-ID
  merken. CoCreateInstance; GetOptions/SetOptions(`fosFor`); SetTitle,
  SetOkButtonLabel; SetFileTypes(1, &spec) ausser in Directory; Save:
  SetFileName, SetDefaultExtension; Startordner ueber
  SHCreateItemFromParsingName + SetFolder. `COMDLG_FILTERSPEC` und die
  UTF-16-Strings bis nach Show per `runtime.KeepAlive` halten.
- Owner: Suche wie `raiseWindow` (`notify/platform_windows.go:588`): eigener
  Prozess, sichtbar, ohne Owner; neu dazu die Bevorzugung der Klasse
  `GLFW30`, nicht das versteckte
  GLFW-Nachrichtenfenster; sonst 0. Show sperrt den Owner und koppelt die
  Eingabe-Queues beider Threads; das ist der akzeptierte Preis. Haengt es im
  Test des Nutzers, wird `Show(0)` benutzt.
- Ergebnis: `hrCancelled` -> cancelled; anderer Fehler -> err; Open per
  GetResults/GetCount/GetItemAt, Save und Directory per GetResult, je
  GetDisplayName(SIGDN_FILESYSPATH), `windows.UTF16PtrToString`,
  CoTaskMemFree. Alles freigeben, `done`.
- `close`: setzt `closeRequested` und sucht mit `EnumThreadWindows(tid)`
  das sichtbare Fenster der Klasse `#32770`, dann
  `PostMessageW(hwnd, WM_COMMAND, IDCANCEL, 0)`; Show kehrt auf seinem
  Thread mit Cancel zurueck. Gibt es das Fenster noch nicht (Show noch nicht
  so weit), wird alle 50 ms erneut gesucht, bis es gefunden ist oder Show
  zurueckkehrt. Der Callback fuer EnumThreadWindows ist ein einziges
  `windows.NewCallback` auf Paketebene (die Zahl der Callbacks ist
  begrenzt). Kein COM-Aufruf von aussen. final = false.
- `platformAvailable()` true. Ohne comctl32-v6-Manifest wirken manche
  Elemente ungestylt; Pruefpunkt fuer den Nutzer, kein Teil von v1.

### GNOME und KDE (`platform_linux.go`, `portal.go`)

Kein kdialog oder zenity: beide Desktops bringen xdg-desktop-portal mit
FileChooser mit (-gnome/-gtk, -kde); ein Hilfsprogramm waeren zwei weitere,
nicht testbare Wege und eine externe Abhaengigkeit, die Abschnitt 43 schon
fuer godbus abgelehnt hat. Fehlt das Portal, tut die Komponente nichts.

- `platformAvailable()` (nur Umgebung, kein I/O ausser stat):
  `XDG_CURRENT_DESKTOP` (an `:` geteilt) oder ersatzweise
  `XDG_SESSION_DESKTOP`/`DESKTOP_SESSION` enthaelt ohne Ruecksicht auf
  Gross-/Kleinschreibung `GNOME`, `KDE` oder `plasma`; und
  `dbus.SessionBusAddress` liefert eine Adresse. XFCE, labwc, sway, ein
  fehlender Bus: false.
- `openPlatform` (einmal, auf der Goroutine aus `Open`): eigene Verbindung
  `dbus.Dial(addr, 25*time.Second)` (die erste Anfrage kann das Portal per
  D-Bus aktivieren), `SetReceiveLimit(1<<20)`, `SetSignalHandler` vor jedem
  AddMatch; Probe `Properties.Get("org.freedesktop.portal.FileChooser",
  "version")` auf `org.freedesktop.portal.Desktop`
  `/org/freedesktop/portal/desktop`; Fehler oder Version < 1 ->
  dauerhaft unsupported. Danach `GetNameOwner` fuer den Absender. Bus-
  Aufrufe (AddMatch, RemoveMatch, GetNameOwner) gehen wie in
  `notify/freedesktop.go:93` und `tray/sni.go:286` ueber
  `Call(dbus.BusName, dbus.BusPath, dbus.BusInterface, ...)`; `internal/dbus`
  hat dafuer keine eigenen Helfer.
- Protokoll in `portal.go`, gegen `portalBus` (`Call`, `SetSignalHandler`,
  `UniqueName`) geschrieben, damit es auf dem Mac testbar ist:
  - `requestPath(unique, token)` ->
    `/org/freedesktop/portal/desktop/request/<unique ohne ':' mit '.'->'_'>/<token>`;
    `newToken()` aus `[A-Za-z0-9_]`, Zaehler plus Zufall.
  - `buildOptions(r, token, version)` -> `a{sv}`: `handle_token` s, `modal`
    b, `accept_label` s, `multiple` b, `directory` b (Version < 3 ->
    nicht dauerhafter ErrUnsupported), `filters` `a(sa(us))` und
    `current_filter` `(sa(us))` mit einer Gruppe aus `ciGlob`-Mustern
    (Typ 0), nicht in Directory; `current_folder` ay mit NUL am Ende (Save
    immer, OpenFile ab Version 4; in M1 gegen die Spezifikation
    `org.freedesktop.portal.FileChooser.xml` pruefen); Save `current_name` s.
  - `ciGlob(".tar.gz")` -> `*.[tT][aA][rR].[gG][zZ]`; GTK und Qt
    verstehen `[...]`.
  - Ablauf: AddMatch `type='signal',sender='<unique des Portals>',interface='org.freedesktop.portal.Request',member='Response',path='<vorhergesagt>'`,
    `pending[path] = done`, dann `OpenFile`/`SaveFile` mit `"ssa{sv}"`
    `(parent_window "", title, options)` auf einer Worker-Goroutine (nie im
    Leser). Weicht der zurueckgegebene Handle ab: Warn, zweite Match-Regel,
    beide Pfade gelten. Call-Fehler: abmelden, RemoveMatch, Fehler.
  - Signal-Handler (Leser-Goroutine, darf nicht blockieren und nicht
    `Call`en, `internal/dbus/conn.go:150-157`): verlangt Interface, Member,
    Signatur `ua{sv}`, `m.Sender ==` Portal-Unique und einen Pfad in
    `pending`; uebergibt an einen gepufferten Kanal, eine Goroutine ruft
    `done` und RemoveMatch.
  - `parseResponse(code, results)`: 0 -> `uris` (`as`, von `internal/dbus`
    als `[]any` geliefert, jedes Element per Typ-Assertion `string`) ueber
    `fileURI`;
    1 -> cancelled; sonst Fehler "the portal ended the request (code N)".
  - `fileURI`: `url.Parse`, Schema `file`, Host "" oder `localhost`, Pfad
    (prozentdekodiert); alles andere ist ein Fehler.
  - `close`: `Request.Close` auf dem Handle, auf einer Goroutine; pending und
    Match entfernen; final = true (nach Close sendet das Portal kein
    Response).
- Das Fenster von gift bekommt weiter Eingaben; der Dialog ist ein fremdes,
  nicht angehaengtes Fenster. Flatpak/Snap liefern Pfade unter
  `/run/user/<uid>/doc/...`; mit `Root` wird das zu onCancel. Beides steht in
  der Paketdoku.

### Tests

Ohne Tag, auf dem Mac in `go test ./filedialog/`:

- `filedialog_test.go`/`present_test.go` mit einem `fakePlatform` ueber
  `withOpener`: einmaliges Oeffnen ueber Rebuilds; nur an der Flanke, auch
  mit nil `onCancel`; Schliessen bei `Presented(false)` ohne Callback und
  bei Unmount; `cancel` vor dem Erscheinen des Dialogs; Pick und Cancel ueber Post auf der UI-Goroutine
  (der Fake meldet nach `done` auf einem Kanal, der Test wartet darauf und
  ruft dann `Settle`, das auf keine Goroutine wartet); OpenMulti gegen einen Pfad (Kuerzung, Log); leere
  Antwort -> Cancel; `ErrBusy`; Belegung frei nach done, nach verworfenem
  done, nach finalem close und nach einem Fehler in der Goroutine; ein
  spaetes done einer alten Anfrage gibt die neue nicht frei; Presented
  true -> false -> true oeffnet erneut (Fake mit `final == true`) bzw.
  liefert `ErrBusy` (Fake mit `final == false` vor dem done); spaetes
  unsupported nach `Presented(false)` setzt keinen Fallback; ein blockierender
  Fake-Opener (1 s) verzoegert `Open` nicht (< 50 ms); unsupported:
  onCancel einmal, onPick nie, `Available()` false, genau ein Error-Record
  (slog-Handler in einen Puffer), auch wenn der erste Dialog keinen Logger
  hat; Fallback: erster fehlgeschlagener Versuch zeigt
  `gifttest.ByType("filepicker.Picker")` ohne onCancel, und der Zustand im
  Inhalt (ein Zaehler) ueberlebt den Wechsel; Root: innen, Wurzel `"."`,
  aussen -> Cancel plus Warn, Symlink-Wurzel (`t.TempDir`, `os.Symlink`),
  Save in Symlink-Wurzel innen und aussen; Endungen mit den Eingaben aus
  `ui/filepicker/model_test.go`; `Mode(Save+1)` und `New(nil, ...)` paniken;
  Validierung (Startordner kein Ordner, `/` im Namen, ungueltiges UTF-8).
- `portal_test.go` mit einem `fakePortalBus`: `requestPath(":1.42", "t")`;
  `buildOptions` je Modus und Version (Directory mit 2 -> unsupported,
  Open mit 2 geht, `current_folder` fuer OpenFile erst mit 4, nicht mit 3); Form von `filters` und Rundreise des `a{sv}` durch
  `(*dbus.Message).Marshal` und `dbus.ReadMessage`; NUL in
  `current_folder`; `ciGlob`; `parseResponse` 0/1/2, ohne `uris`;
  `fileURI` mit `%20`, Unicode, `file://localhost/x`, Fehler fuer
  `file://host/x` und `https://`; Signal mit falschem Pfad, Interface,
  Signatur oder Absender wird ignoriert; AddMatch vor Call; Response vor
  der Antwort mit dem Handle; `Close` beim Abbruch.
- `winlogic_test.go`: `fosFor` je Modus, `filterSpec`, `defaultExtension`,
  `hresult`, alle GUIDs gegen die Bytes des `windows.GUID`-Layouts.

Mit Tag, echtes System, per Variable gesperrt:

- `platform_darwin_test.go`: Tag `darwin && !ios`, Struktur von `tray/tray_darwin_test.go:25-47`
  (`init(){runtime.LockOSThread()}`, `TestMain` mit `m.Run` auf einer
  Goroutine und der Run-Loop auf dem Haupt-Thread, nur wenn
  `GIFT_FILEDIALOG_MACOS=1`, sonst direkt `m.Run`). `TestMacOSLoads` immer
  (dlopen, Klassen). `TestMacOSPanel` mit Variable: jeder Modus oeffnet ohne
  Fenster und wird nach 500 ms per `close` geschlossen -> cancelled; Save
  mit Name und `t.TempDir()` als Ordner, dann `ok:` an das Panel auf der
  Haupt-Queue -> `<tmp>/<name>`.
- `platform_windows_test.go`: Groessen von `COMDLG_FILTERSPEC` (16 Byte auf
  64 Bit, 8 auf 32); mit `GIFT_FILEDIALOG_WINDOWS=1` ein Open, das nach
  500 ms per `close` endet -> cancelled (fuer den Nutzer).
- `platform_linux_test.go`: `GIFT_FILEDIALOG_DBUS=1` exportiert auf einer
  zweiten `dbus.Conn` mit `RequestName` ein falsches
  `org.freedesktop.portal.Desktop` (Property `version`, OpenFile/SaveFile,
  die Response *nach* ihrer Antwort von einer Goroutine senden, und
  `Request.Close`) und faehrt `openPlatform` mit `XDG_CURRENT_DESKTOP=GNOME`
  durch: Open, OpenMulti, Directory, Save, Abbruch, Close, Version 2.
  Kommando (so auch im Kommentar der Testdatei):
  `docker run --rm --platform linux/arm64 -v "$PWD":/src -w /src golang:1.27-trixie sh -c 'apt-get update -qq && apt-get install -y -qq dbus && dbus-run-session -- env GIFT_FILEDIALOG_DBUS=1 go test ./filedialog/ -run DBus -v'`.
  `GIFT_FILEDIALOG_PORTAL=1` interaktiv auf echtem GNOME oder KDE, fuer den
  Nutzer.

### Pruefkommandos

Basis fuer jeden Meilenstein (`<pkgs>` = die bis dahin existierenden
Pakete, ab M5 mit `./cmd/example-filedialog/`):

```text
gofmt -l filedialog cmd   # leer
go vet ./... && go test ./...
go test -race ./filedialog/          # nur wenn `xcrun --version` geht; sonst vermerken
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go vet <pkgs>
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go vet <pkgs>
GOOS=windows GOARCH=amd64 go vet <pkgs>
GOOS=windows GOARCH=arm64 go vet <pkgs>
GOOS=windows GOARCH=386   go vet <pkgs>
GOOS=darwin  GOARCH=arm64 go vet <pkgs>
GOOS=freebsd GOARCH=amd64 go vet ./filedialog/
GOOS=js GOARCH=wasm go vet ./filedialog/
```

Kein `GOOS=ios` (braucht externes cgo-Linken); die Pruefung mit cgo und
Xcode-Werkzeugen fuer Android und iOS steht in Abschnitt 52. Ab M5 zusaetzlich
`go run ./docs/apigen`, `go test ./docs/...` und `hugo build` in
`docs/gift.dev` ohne Warnungen.

### Meilensteine

Jeder Meilenstein endet in etwas Pruefbarem, mit seinen Pruefkommandos und
einem Commit auf diesem Branch (Conventional Commit mit Scope, Betreff
englisch und klein, z. B. `feat(filedialog): ...`; Rumpf englische Prosa je
Plattform mit Mechanik, Grenzen und was geprueft ist und was nicht;
Trailer `Co-Authored-By`). Kein Push. Abnahme ist geteilt in das, was der
Agent selbst prueft (blockierend), und das, was nur ein Mensch am Dialog
pruefen kann (in diesem Abschnitt als "offen" vermerkt, nicht blockierend).

**M0: API, Kern, Nichts-tun ueberall.**
Dateien: `doc.go`, `filedialog.go`, `present.go`, `request.go`,
`opener.go`, `platform_unsupported.go`, `filedialog_test.go`,
`present_test.go`; vorlaeufig `platform_darwin.go`, `platform_windows.go`,
`platform_linux.go` mit `platformAvailable()` false und `openPlatform` ->
`ErrUnsupported` "not implemented yet". Abnahme: alle Kern- und
PresentView-Tests gruen, alle Cross-Vets gruen, keine neue Abhaengigkeit.

**M1: Portal-Protokoll, portabel.**
Dateien: `portal.go`, `portal_test.go`. Abnahme: Tests gruen inklusive
Marshal/ReadMessage-Rundreise.

**M2: Linux-Plattform.**
Dateien: `platform_linux.go` (Erkennung, Dial, Probe, GetNameOwner,
Verdrahtung), `platform_linux_test.go`. Vorab `docker info`; geht das
nicht, wird M2 als "nicht gegen dbus-daemon geprueft" vermerkt und weiter
gemacht. Abnahme (Agent): der Docker-Test laeuft gruen; mit
`XDG_CURRENT_DESKTOP=XFCE` oder `GIFT_KIOSK=1` liefert `Available()` false
und onCancel kommt. Offen (Nutzer): GNOME und KDE Plasma 6 interaktiv,
Anhaengen einer Endung unter KDE.

**M3: macOS.**
Dateien: `platform_darwin.go`, `platform_darwin_test.go`; vorgezogen ein
erster `cmd/example-filedialog/main.go`. Abnahme (Agent):
`go test ./filedialog/` und `GIFT_FILEDIALOG_MACOS=1 go test ./filedialog/ -run MacOS -v`
gruen; `grep -rnE '"(runModal|dispatch_sync)' filedialog/` leer (nur Selektor- und Symbol-Strings, Kommentare zaehlen nicht);
`GIFT_FILEDIALOG_SELFTEST=1 go run ./cmd/example-filedialog` oeffnet je
Modus ein Panel als Sheet, zaehlt eine Sekunde lang Updates (mindestens 20
erwartet, sonst gilt das Sheet-Risiko oben und es wird auf das freie Panel
umgestellt), schliesst per Code und gibt die Zaehler aus. Offen (Nutzer):
echte Auswahl je Modus, Escape, Nachfrage vor Ueberschreiben, Fokus nach
dem Sheet.

**M4: Windows, best effort.**
Dateien: `winlogic.go`, `winlogic_test.go`, `platform_windows.go`,
`platform_windows_test.go`. Reine Logik zuerst, auf dem Mac getestet.
Abnahme (Agent): Tests gruen, drei Windows-Vets gruen,
`GOOS=windows GOARCH=amd64 go build -o /tmp/... ./cmd/example-filedialog`
gelingt. Status "umgesetzt, nicht geprueft", bis der Nutzer
`GIFT_FILEDIALOG_WINDOWS=1 go test ./filedialog/ -run Windows -v` und das
Beispiel auf Windows 11 meldet (dabei: Owner gesperrt, kein Haenger, Optik).

**M5: Beispiel, Kitchen Sink, Doku, PLAN.**
- `cmd/example-filedialog/main.go` fertig: Modus-Wahl, Umschalter "nativ /
  In-App / nativ sonst In-App", Endungsfeld, Startordner (Home), Knopf,
  letztes Ergebnis oder "cancelled", Statuszeile `Available()`, slog auf
  stderr (Debug), Selbsttest aus M3. Benutzt `Present(...).Root(home)` und
  `Fallback(filepicker.New(os.DirFS(home), ...))`, damit beide Wege
  dieselben Pfade liefern.
- `cmd/example-kitchensink/filedialog.go`: Seite in der Form von
  `cmd/example-kitchensink/tray.go:28-38`: `showcase.Demo{Name: "file-dialog",
  Group: "system", Title: "File dialog", Summary: "The system's own open,
  folder and save dialog, or the in-app picker where there is none.",
  Width: 560, Height: 460}`, `build: fileDialogPage`,
  `source: "cmd/example-kitchensink/filedialog.go"`; mit `Present` und
  `Fallback`, ohne Post-Hilfe, Start mit `presented == false` (sonst oeffnet
  `TestEveryDemoRunsOnItsStage` einen Dialog); keine Showcase-Demo, weil ein
  nativer Dialog sich nicht aufnehmen laesst.
- `filedialog/doc.go` endgueltig; `ui/filepicker/doc.go:12-17` bekommt einen
  Absatz mit Verweis auf `filedialog` und `Fallback`.
- Doku-Seite `docs/gift.dev/content/docs/concepts/file-dialogs.md`
  (`title: File dialogs`, `weight: 20`): Einleitung, Usage mit den drei
  Varianten, Systeme, wann nichts passiert, Pfade und Root, Related; die
  Seite des File-Pickers bekommt einen Gegenlink; `README.md` "Picking
  Files" einen Absatz. Gegenlink in
  `docs/gift.dev/content/docs/components/dialogs/file-picker/index.md`. Shortcodes als
  `{{< api pkg="filedialog" type="PresentView" >}}`. `"filedialog"` kommt in
  die Paketliste von `docs/apigen/main.go`, weil `PresentView` eine View ist
  wie `ui/filepicker`; dann `go run ./docs/apigen`. Regeln aus
  docs/MAINTAINING.md (Englisch, zweite Person, Praesens, gegen den Code
  geprueft, keine PLAN-Verweise).
- PLAN.md: dieser Abschnitt wird vom Entwurf zum Bericht (Status je
  Plattform wie in Abschnitt 47); Abschnitt 3 bekommt
  `filedialog/` im Baum nach `tray/`, `internal/dbus` "Abschnitte 43, 47, 48",
  und der Absatz, der mit "`notify` und `tray` sind mit den Abschnitten 43
  und 46" beginnt, nennt `filedialog` (und korrigiert 46 zu 47); Abschnitt
  24 nach dem Satz "Geschrieben wird nie." den Satz "Seit Abschnitt 48 gibt es zusaetzlich den Dialog des
  Systems, wo ein Desktop da ist; fuer Kiosk und Tests bleibt es bei dieser
  Entscheidung."
- Abnahme: volle Pruefkommandos, Doku-Generator und Hugo gruen, die
  Doku-Schnipsel kompilieren (kurz als `_test.go` vetten, dann loeschen),
  das Beispiel laeuft auf dem Mac.

**M6, optional nach Freigabe: X11-Elternfenster fuer das Portal.**
`filedialog/x11parent_linux.go` mit einem Xlib-Loader nach
`clipboard/clipboard_x11.go:248-283`: `_NET_CLIENT_LIST`, Eintrag mit
`_NET_WM_PID == os.Getpid()`, sonst WM_CLASS; hoechstens 200 ms, sonst "".
Reine Funktion `formatParent(xid) == "x11:<hex>"` mit Test. Wayland-Handles
gehen nicht, Ebitengine 2.10 ist X11/XWayland.

### Entscheidungen (Voreinstellung, bei Freigabe aenderbar)

1. Nicht verfuegbar heisst: nichts erscheint, `onCancel` ueber Post (oder
   Fallback), einmal geloggt, `Available()` false. Wer "nichts tun" streng
   als "kein Callback" liest, bekommt eine Anwendung mit haengendem
   `presented`; darum diese Wahl.
2. Kein kdialog/zenity.
3. macOS als Sheet, freies Panel nur ohne Fenster oder wenn M3 Probleme
   zeigt; nie `runModal`.
4. Windows schliesst aus dem Code per `IDCANCEL` an den Dialog, nicht per
   `IFileDialog::Close` von fremdem Thread.
5. Eine Filtergruppe, kein "Alle Dateien", wie beim In-App-Picker.
6. `Mode` ist ein Alias von `filepicker.Mode`.
7. Haupt-Queue-Helfer aus tray kopiert; ein gemeinsames `internal/macmain`
   ist eine spaetere Aufraeumarbeit.
8. Abschnittsnummer 48 nach dem zweiten "47" (DisclosureGroup), das nicht
   umnummeriert wird.

## 49. Dateien und Inhalte von aussen ablegen (Drag and Drop)

Anlass (05.11.2026): Dateien aus dem Finder, dem Explorer, Nautilus oder
Dolphin in ein Fenster von gift ziehen, und die Anwendung reagiert darauf;
wo es geht, auch Text und Web-Adressen. Zielsysteme sind macOS, Windows,
Linux GNOME und Linux KDE. Auf jedem anderen System (js/wasm, Android,
iOS, BSDs) tut die Funktion nichts: eine Ablageflaeche ist dort eine
gewoehnliche View, `DropCapabilities` ist der Nullwert, und es gibt, wie
bei der Zwischenablage, einmal eine Debug-Zeile, sobald ein Ziel gebaut
wird. Status: umgesetzt (M1 bis M7, 05.11.2026); siehe "Ergebnisse" am
Ende des Abschnitts.

Kein eigenes Paket: Ablegen ist Eingabe wie das Kontextmenue. Der Kern
(`gift`) bekommt Sitzung und Ereignisse, `ui` die View, `backend/ebiten`
die Quellen und die nativen Schichten.

### Was Ebitengine 2.10.5 liefert

Geprueft im Quelltext (`E` = Modulcache `ebiten/v2@v2.10.5`):

- `ebiten.DroppedFiles() fs.FS` (`E/run.go:793`) auf allen drei
  Plattformen. Es ist genau einen Tick sichtbar und wird dann geleert
  (`E/internal/ui/input.go:311`). Ein Drop geht nicht verloren, weckt gift
  aber nicht: auf dem reinen Ebiten-Pfad kommt er bis zu 1/IdleTPS spaeter
  an. Fenster im Hintergrund bekommen Drops (`SetRunnableOnUnfocused`
  ist standardmaessig an).
- Ebitens Cursor kommt nur aus dem Abfragen pro Frame
  (`E/internal/ui/ui_glfw.go:1397`: `mouseLocationOutsideOfEventStream`,
  `GetCursorPos`, `XQueryPointer`). Ebiten setzt keinen Cursor-Callback;
  die Punkte aus XdndPosition, `performDragOperation:` und
  `DragQueryPoint` erreichen `CursorPositionF` nie
  (`E/internal/glfw/input.go:103-114`, `:324`). Unter macOS, Windows und
  echtem X11 folgt der abgefragte Zeiger einem fremden Drag. Unter
  XWayland ist das fuer Bewegung und Drop unbelegt.
- Es fehlen Betreten und Verlassen, Text, Web-Adressen, versprochene
  Dateien (Fotos) und virtuelle Dateien (Outlook).
- macOS (`E/internal/glfw/cocoa_window_darwin.go:869-921`, `:1124`): nur
  `public.url` registriert, nur Datei-URLs gelesen, `draggingEntered:`
  antwortet immer Generic, `performDragOperation:` immer YES. Die
  View-Klasse heisst `GLFWContentView`. `draggingUpdated:`,
  `draggingExited:`, `concludeDragOperation:` und `draggingEnded:` fehlen.
  `performDragOperation:` und `concludeDragOperation:` laufen im selben
  `PollEvents` vor allen Ticks des Frames (`ui_glfw.go:1382`,
  `E/internal/ui/context.go:219`); ein nativer Drop und Ebitens `fs.FS`
  landen also im selben Tick.
- Windows (`E/internal/glfw/win32_window_windows.go:1216-1236`,
  `:1299-1309`, `:1383`): `DragAcceptFiles` und `WM_DROPFILES`, nur
  `CF_HDROP`, kein OLE. Fuer erhoehte Prozesse sind `WM_DROPFILES`,
  `WM_COPYDATA` und `WM_COPYGLOBALDATA` freigegeben.
- Linux (`E/internal/glfw/x11_window_linbsd.go:1530-1677`): reines X11,
  XDND 5, nur `text/uri-list`, kein `XdndLeave`. Nicht-`file:`-URIs (KDE
  `smb:`) werden zu Pfaden unter dem Arbeitsverzeichnis, deren `os.Stat`
  scheitert (`E/internal/glfw/init_linbsd.go:17-56`).
- Native Handles gibt Ebiten nicht heraus. `RunOnMainThread` wirkt erst,
  wenn das Fenster existiert (`E/internal/ui/ui_desktop.go:391`), und gift
  laeuft im Mehrthread-Modus (`backend/ebiten/run.go:487-497`), der Aufruf
  aus Update verklemmt also nicht. Native Schichten werden deshalb im
  ersten Update eingerichtet, nicht in `Run`.
- Das virtuelle `fs.FS` (`E/internal/file/file_notjs.go`) legt
  Zwischenverzeichnisse an, wenn die Pfade aus verschiedenen Ordnern
  kommen. Ein Zwischenverzeichnis hat als `DirEntry` ein `Info().Sys() ==
  nil` (`virtualDirFileInfo`, `:449`); ein abgelegter Eintrag hat die
  `FileInfo` aus Ebitens `os.Stat`. Beide implementieren `AbsPather`.
  `virtualDir.ReadDir(-1)` bricht beim ersten gescheiterten `os.Stat` ab
  und liefert dahinter nil-Eintraege (`:398-413`).

### Wie es andere machen

SDL3 (`DROP_BEGIN/POSITION/FILE/TEXT/COMPLETE`, unter Windows OLE mit
Rueckfall auf `WM_DROPFILES`), Qt, Tauri, Avalonia, Compose Desktop und
Flutters `desktop_drop` haben eine Sitzung aus Betreten, Bewegen, Verlassen
und Ablegen. GLFW hat nur den Drop; Enter ist dort seit Jahren offen
(glfw#1898). Fyne (`Window.SetOnDropped`) und Wails liefern nur den Drop
mit Position, fensterweit; Gio kennt keine Drops von aussen. Vorbild der
API ist SwiftUI, `dropDestination(for:action:isTargeted:)`: ein Ziel pro
View, Position lokal, `isTargeted` fuer die Hervorhebung. Uebernommen:
Verlassen kommt immer, auch nach dem Drop (SDL `COMPLETE`); das innerste
passende Ziel bekommt den Drop, eine Ablehnung geht an die Eltern
(`desktop_drop`).

### Der gemeinsame Nenner

| Faehigkeit                         | macOS   | Windows | GNOME              | KDE                |
|------------------------------------|---------|---------|--------------------|--------------------|
| Dateien und Ordner ablegen         | ja (M3) | ja (M3) | ja (M3)            | ja (M3)            |
| Position des Drops                 | ja      | ja      | X11 ja, Wayland unbelegt | X11 ja, Wayland unbelegt |
| Live: Betreten, Bewegen, Verlassen | ja (M4) | ja (M5) | nein               | nein               |
| Text und Web-Adressen              | ja (M4) | ja (M5) | nein               | nein               |
| Zeiger zeigt Annehmen/Ablehnen     | ja (M4) | ja (M5) | immer an           | immer an           |
| Erhoeht laufender Prozess          | –       | nur Dateien, nicht live (M3-Pfad) | – | – |

GNOME und KDE meinen jeweils die Wayland-Sitzung (gift unter XWayland) und
die X11-Sitzung. Andere Linux-Desktops und der Kiosk (labwc) bekommen
dasselbe wie GNOME, ohne Zusage: es haengt am X11-Pfad, nicht am Desktop,
und wird nicht abgeschaltet.

Was gift verspricht:
- Ein Drop erreicht das innerste sichtbare, aktivierte Ziel unter der
  Position, das eine der abgelegten Arten annimmt; lehnt es ab, das
  naechste darueber. Ein aktives Modal (`FocusTrap`) begrenzt die Suche auf
  seinen Teilbaum; Ziele dahinter bekommen nichts. Popover und Menues der
  oberen Ebene sind nie Ziel.
- Jede Live-Sitzung endet mit Verlassen: nach dem Drop, beim Abbruch, und
  wenn das Ziel versteckt oder deaktiviert wird. Einzige Ausnahme: ein
  ausgehaengtes Ziel bekommt nichts mehr. Ohne Live-Sitzung (Linux,
  M3-Pfad) kommt nur der Drop; die Hervorhebung erscheint dann nie.
- Liegt die Position eines Drops ausserhalb des Fensters (veralteter
  Zeiger unter XWayland), geht er an das aeusserste Ziel, das das ganze
  Fenster bedeckt; gibt es keins, wird er mit einer Debug-Zeile verworfen.
- Dateien sind absolute Pfade. gift oeffnet keine Datei; nur Ebiten
  stat-et die abgelegten Pfade. Ein Drop verschiebt den Fokus nicht und
  aktiviert das Fenster nicht. `Items` gehoeren dem Empfaenger.
- Nur Kopieren; kein Verschieben, keine Verknuepfung.

### API

Kern, Paket `gift`:

```go
type DropKind uint8 // Bitmenge
const (
	DropFile DropKind = 1 << iota // Datei oder Ordner, als Pfad
	DropText                      // Klartext
	DropURL                       // Web-Adresse, kein file:
)

type DropItem struct {
	Kind DropKind
	Path string // DropFile: absolut
	Dir  bool   // DropFile: ein Ordner
	Text string // DropText
	URL  string // DropURL, unveraendert
}

type DropData struct{ Items []DropItem }
func (d DropData) Kinds() DropKind
func (d DropData) Files() []string
func DropFiles(paths ...string) DropData // Dir per os.Stat; fuer Tests und Demos
func DropTextData(s string) DropData

// Was EventDragEnter, EventDragOver und EventDrop tragen.
type DropInfo struct {
	// Waehrend des Drags die gemeldeten Arten, 0 = unbekannt.
	// Bei EventDrop gleich Data.Kinds().
	Kinds DropKind
	Data  DropData // nur bei EventDrop
}
func (c *EventContext) Drop() (DropInfo, bool) // false bei anderen Ereignissen

// Was die Plattform kann; Nullwert = nichts.
type DropCapabilities struct {
	Kinds DropKind
	Live  bool // Betreten, Bewegen, Verlassen waehrend des Drags
}
func (b *BuildContext) DropCapabilities() DropCapabilities // nil-sicher
func (c *Context) DropCapabilities() DropCapabilities

// Neue EventKinds nach EventContextMenu; Event bleibt ohne Zeiger.
EventDragEnter, EventDragOver, EventDragLeave, EventDrop
func (e Event) IsDrag() bool // IsPointer bleibt, wie es ist

// Element: ein eigener Interactor nur fuer Drag-Ereignisse. Ein Knoten
// mit nil-Interactor und gesetztem DropTarget bleibt fuer Zeiger
// durchsichtig, Hover und Druck der Eltern bleiben also erhalten.
DropTarget Interactor
// Interaction:
DropTargeted bool // dieser Knoten ist das aktuelle, annehmende Ziel

// Eintrittspunkte fuer Backends, gifttest und giftauto (Eingabephase):
func (a *App) DragOver(pos geom.Point, kinds DropKind)
func (a *App) DragLeave()                // ohne Sitzung: nichts
func (a *App) Drop(pos geom.Point, d DropData) (accepted bool)
func (a *App) DropAccepted() bool        // nimmt das Sitzungsziel an?
func (a *App) HasDropTargets() bool      // sichtbare, aktivierte Ziele
func (a *App) SetDropCapabilities(DropCapabilities) // Invalidate bei Aenderung
func (a *App) NodeDropTargeted(NodeRef) bool        // fuer gifttest und /tree
```

UI, Paket `ui`, Datei `ui/drop.go`:

```go
type DropDestinationView struct{ ... } // RegisterType("ui.DropDestination")
func DropDestination(content gift.View) DropDestinationView
// Modifier mit Wert-Empfaenger: Key, Flex, CornerRadius,
// Accepts(gift.DropKind) /* 0 = alle */, OnDrop(func(DropInfo) bool),
// OnTargeted(func(bool)), Highlight(bool) /* Feld noHighlight */,
// Disabled(bool) /* nimmt nur das Ziel weg, nicht den Inhalt */

type DropInfo struct {
	Items    []gift.DropItem // nur die angenommenen Arten
	Location geom.Point      // logische Pixel, lokal zur Flaeche
}
func (d DropInfo) Files() []string
```

- Annehmen: `Kinds == 0` oder `Kinds & accepts != 0`. `OnDrop` bekommt
  nur die Items der angenommenen Arten; liefert es false, gilt das als
  Ablehnung, und der Drop geht hinauf.
- Hervorhebung, gemalt aus `Interaction.DropTargeted` nach den Kindern,
  ohne Neuaufbau: Rand 2 px in `ColorAccent`, Flaeche `Fade(ColorAccent,
  0.12)`, Ecken aus `CornerRadius`.
- Eine fensterweite Ablage ist eine `DropDestination` um die Wurzel.

### Sitzung im Kern

- Zustand in `inputState`: aktiv, Position, Arten, Ziel, ein `DropInfo`
  fuer `EventContext.Drop`.
- `DragOver` ruft das Backend in jedem Tick einer Live-Sitzung. Der Kern
  macht jedes Mal den Treffertest, mit dem Praedikat `interactor != nil ||
  dropTarget != nil` und denselben Regeln fuer Clip, Hidden und
  Ueberlagerung (`hittest.go:116`). Von dort geht es die Eltern hinauf zum
  ersten Knoten mit `DropTarget`, nicht deaktiviert, innerhalb von
  `a.focusRoot()` (`focus.go:226`). Er bekommt `EventDragEnter` oder
  `EventDragOver` direkt. `true` heisst annehmen; lehnt er ab, kommt der
  naechste. Bei einem Zielwechsel bekommt das alte Ziel `EventDragLeave`.
  `Over` geht nur bei geaenderter Position, Art oder Ziel hinaus. Die
  Pflege von `DropTargeted` und `markNeedsPaint` folgt `updateHover`
  (`input.go:1680`). Ohne Allokation, geprueft mit `testing.AllocsPerRun`.
- Waehrend einer Live-Sitzung ruht der gewoehnliche Hover: `clearHover`
  fuer die Maus, `updateHover` setzt aus, und nach dem Verlassen bringt
  der naechste `PointerMove` ihn zurueck. Ohne Live-Sitzung (Linux) bleibt
  der Hover, das steht in der Doku.
- `Drop`: der Kern macht einen `DragOver`, wenn keine Sitzung aktiv ist,
  dann geht `EventDrop` an das Ziel. Lehnt es ab, wird weiter hinauf
  gesucht. Ein Vorfahre, der den Drop annimmt, bekommt nur `EventDrop` und
  keine Betreten/Verlassen. Danach immer `DragLeave`. Bei einer Position
  ausserhalb des Fensters gilt die Regel oben.
- Versteckt (`applyHidden`, `reconcile.go:286`) oder deaktiviert
  (`applyElement`): `DropTargeted` loeschen, neu malen und
  `deferNotice(ziel, noticeDragLeave)`. Dafuer kommt eine neue Notice-Art
  in `pending.go`. Ausgehaengt (`forgetNode`, `input.go:1888`): vergessen,
  ohne Ereignis.
- Zaehler `a.in.dropTargets` fuer `HasDropTargets`, nach dem Muster von
  `applyKeyFallback` (`reconcile.go:369`): erhoeht und verringert bei einem
  Wechsel in `applyElement` und `applyHidden`, verringert im Unmount neben
  `a.keyFallbacks--` (`reconcile.go:610`).
- `EventDrop` ist wie die Zwischenablage von der Allokationsregel
  ausgenommen (`input.go:525`).

### Backend: Quellen und Dateien

Dateien in `backend/ebiten`:
- `drops_on.go` (`(darwin && !ios) || windows || (linux && !android)`)
  setzt `inputBridge.dropped = eb.DroppedFiles`.
- `drops_off.go` (die Verneinung) laesst es nil. Ebiten im Browser liefert
  auch Drops; die werden bewusst nicht gelesen.
- `drop_darwin.go` (`darwin && !ios`) und `drop_windows.go`
  (`windows && (amd64 || arm64)`) sind die nativen Schichten.
- `drop_native_other.go` (der Rest) liefert nil.

Ablauf:
- `pollDrops()` laeuft in `poll()` (`input.go:254`) nach `pollMouse`
  (`:340`). Es liest den Cursor selbst und haengt nicht davon ab, ob
  `pollMouse` lief.
- Bei `Config.NoInput` gibt es keine Bruecke und damit keine Drops. Bei
  `NoMouse` werden Drops zugestellt, Live-Ereignisse nicht. Eine geparkte
  Touch-Emulation aendert nichts. Drag-Ereignisse setzen `Pos` und
  `Inside` selbst, nie aus `p.pos`.
- Ebiten-Pfad:
  - Position ist `logical(CursorPositionF)`.
  - Pfade nur ueber `fs.ReadDir` ab `"."`, nie ueber `Open`. Ein Eintrag
    mit `Info().Sys() == nil` ist ein Zwischenverzeichnis und wird
    durchlaufen. Jeder andere ist abgelegt: Pfad aus `AbsPath()`, `Dir`
    aus `IsDir()`.
  - Liefert `ReadDir` einen Fehler, gelten die Eintraege bis zum ersten
    nil, und es gibt einmal eine Debug-Zeile. Dass die Eintraege dahinter
    verloren gehen, ist Ebitens Grenze und steht in der Doku.
- Native Schichten:
  - Einrichtung im ersten Update ueber `eb.RunOnMainThread`, einmal
    (`sync.Once`).
  - Sie liefern Art, Position, Verlassen und Daten in eine Mutex-Queue,
    rufen `game.wake()` und werden in `pollDrops` geleert. Das folgt
    `wheelphase_darwin.go:130` und `evdev_linux.go:180`; die Queue nutzt
    ihren Slice wieder.
  - Die Position rechnen sie in Ebitens Cursor-Einheit um und reichen sie
    dann durch `logical()`. Die Tests vergleichen sie mit
    `CursorPositionF`.
  - Misslingt die Einrichtung, bleibt der Ebiten-Pfad, und es gibt eine
    Debug-Zeile. `GIFT_DROP_NATIVE=0` schaltet beide Schichten ab, als
    Notausgang.
- Eine Quelle der Wahrheit: ist eine native Schicht aktiv, liefert sie
  auch die Dateien. `pollDrops` leert zuerst die native Queue. Ein
  `fs.FS` von Ebiten wird verworfen, wenn im selben oder in den zwei
  vorigen Updates ein nativer Drop kam; sonst wird es sofort zugestellt
  (Sicherung, etwa fuer `WM_DROPFILES` einer Nicht-OLE-Quelle).
- Antwort an das System: macOS `NSDragOperation` und Windows `pdwEffect`
  verlangen eine synchrone Antwort, gifts Baum lebt aber auf der
  UI-Goroutine.
  - Nach jedem `app.Update` schreibt das Backend `DropAccepted()` in ein
    Atomic. Die Schicht antwortet damit, einen Frame spaet; vor der ersten
    Antwort gilt `HasDropTargets()`.
  - Die Antwort ist Copy, und zwar nur, wenn die Quelle Copy erlaubt
    (macOS `draggingSourceOperationMask`, Windows das eingehende
    `*pdwEffect`). Sonst lautet sie None.
- `SetDropCapabilities` ruft `Run` mit Dateien auf den drei Plattformen
  auf. Ist eine native Schicht aktiv, folgen im ersten Update Text,
  Adressen und `Live`.
- Ein Leerlauf-Tick ohne Drop allokiert nichts (`AllocsPerRun` auf
  `poll`).

### macOS (M4)

- Die Klasse kommt von `objc.GetClass("GLFWContentView")`, nie von
  `object_getClass` der View, weil KVO deren Klasse austauscht (Commit
  39a4e6c). Mit purego `Class.AddMethod` und `NewIMP` kommen hinzu:
  `draggingUpdated:` (`Q@:@`), `draggingExited:`, `concludeDragOperation:`
  und `draggingEnded:` (`v@:@`). Liefert `AddMethod` false, hat Ebiten die
  Methode inzwischen selbst: dann nichts installieren und beim Ebiten-Pfad
  bleiben.
- Die View ist die Content-View des Fensters aus `NSApp.windows`, geprueft
  mit `isKindOfClass:`. Sobald `HasDropTargets()` zum ersten Mal wahr ist,
  ruft gift `registerForDraggedTypes:` mit der vollen Liste
  `public.file-url`, `public.url` und `public.utf8-plain-text` auf. Die UTIs
  stehen als Literale wie in `clipboard_darwin.go:58`. Vorher bleibt es bei
  Ebitens `public.url`, weil Ebitens `draggingEntered:` alles mit Generic
  beantwortet und eine App ohne Ziel sonst Text-Drags anzeigen wuerde.
- `draggingUpdated:` liest die Arten aus `[[info draggingPasteboard]
  types]` und die Position aus `draggingLocation`, umgerechnet mit
  `convertPoint:fromView:nil` und auf die Hoehe gespiegelt. Beides geht in
  die Queue, die Antwort kommt aus dem Atomic. Das erste Update nach der
  Ruhe gilt als Betreten.
- `concludeDragOperation:` kommt, weil Ebitens `performDragOperation:`
  immer YES liefert. Es liest `readObjectsForClasses:[NSURL]`; Pfade kommen
  ueber `fileSystemRepresentation` wie bei Ebiten `:908`, weil der Finder
  File-Reference-URLs liefert. Vorrang:
  - Sind Datei-URLs da, nur `DropFile`.
  - Sonst Adressen, und den Text nur, wenn er getrimmt keiner Adresse
    gleicht.
  - Sonst `DropText`.

  Dieselbe Regel gilt waehrend des Drags fuer die Arten. So landet ein
  Finder-Drag, der auch Text traegt, beim Dateiziel.
- `draggingExited:` und `draggingEnded:` legen Verlassen in die Queue. Die
  Queue fasst Folgen von Verlassen zusammen.
- Nicht umgesetzt: versprochene Dateien (`NSFilePromiseReceiver`) und
  Sandbox-Bookmarks. Ein Drag aus Fotos wird wie bisher abgelehnt.
- Aufwand etwa 300 Zeilen.

### Windows (M5)

- Auf dem Main-Thread:
  - Ist das Token erhoeht (`TokenElevation`), nichts tun. OLE ueber
    Integritaetsstufen geht nicht, Ebitens `WM_DROPFILES` schon.
  - Sonst `OleInitialize`. `S_OK` und `S_FALSE` sind in Ordnung,
    `RPC_E_CHANGED_MODE` oder ein anderer Fehler heisst Ebiten-Pfad.
- HWND per `EnumThreadWindows(GetCurrentThreadId())`, Klasse `GLFW30` und
  `WS_EX_ACCEPTFILES`. Das schliesst GLFWs verstecktes Nachrichtenfenster
  gleicher Klasse aus (`win32_window_windows.go:1382`).
- `RegisterDragDrop(hwnd, target)`. Das `IDropTarget` ist in reinem Go
  geschrieben, mit statischer Vtable aus `windows.NewCallback` wie in
  `notify/platform_windows.go:625`. `QueryInterface` beantwortet
  `IID_IUnknown` und `IID_IDropTarget`. `POINTL` kommt auf amd64 und arm64
  als ein Register (x unten, y oben).
- `DragEnter` und `DragOver` lesen die Arten per
  `IDataObject::QueryGetData` fuer `CF_HDROP`, `CF_UNICODETEXT` und
  `UniformResourceLocatorW`. Die Position ergibt sich aus `ScreenToClient`
  geteilt durch `eb.Monitor().DeviceScaleFactor()`.
- `DragLeave` meldet Verlassen. `Drop` holt die Daten per `GetData`: Pfade
  per `DragQueryFileW`, Text per `GlobalLock`, danach `ReleaseStgMedium`.
  Fuer die Arten gilt derselbe Vorrang wie unter macOS.
- Beim Beenden `RevokeDragDrop` und `OleUninitialize`.
- Strukturgroessen werden zur Kompilierzeit geprueft: `FORMATETC` 32,
  `STGMEDIUM` 24, `POINTL` 8 Bytes, mit dem Muster
  `var _ [unsafe.Sizeof(x) - N]byte` und der Umkehrung.
- Optional am Ende: `IDropTargetHelper`, damit das Drag-Bild des Explorers
  ueber dem Fenster sichtbar bleibt. Faellt weg, wenn es Aerger macht.
- Nicht umgesetzt: virtuelle Dateien (`CFSTR_FILEDESCRIPTORW`, Outlook).
- Aufwand etwa 600 Zeilen.

### Linux: Ergebnis der Recherche, keine eigene Schicht

Ein XdndProxy auf einem eigenen Fenster wuerde Verlassen und Text bringen,
aber nur in X11-Sitzungen. In den Standard-Sitzungen beider Desktops sind
die Quellen Wayland-nativ. Die Bruecke des Compositors schickt dort jede
XDND-Nachricht direkt an das Fenster und kennt keinen Proxy: Mutter
`src/wayland/meta-xwayland-dnd.c`, KWin `src/xwayland/drag_wl.cpp` (Klasse
`Xvisit`). Eine zweite X-Verbindung sieht diese Nachrichten nie, nur der
Ersteller des Fensters sieht sie, also GLFW.

Ohne Fork bleibt Linux deshalb bei Dateien und der abgefragten Position.
Verlassen, Text und eine Position aus XdndPosition gehoeren in Ebitens
Go-Port von GLFW (`x11_window_linbsd.go:1530`), als Beitrag upstream und
nicht in diesem Plan.

Die bekannten Fehler der Bruecken liegen ausserhalb von gift: Mutter 3.34
und 41, KWin 437406 und 448867. Die Abnahme prueft aktuelle Versionen.

### Tests ausserhalb von gifttest

- Die Fenstertests liegen im neuen Testpaket `backend/ebiten/droptest`,
  das nur aus `_test.go` besteht. Das Vorbild ist
  `tray/tray_darwin_test.go:25`: `init` sperrt den Main-Thread, und
  `main_test.go` hat ein eigenes `TestMain`.
  - Ist `GIFT_DROP_X11`, `GIFT_DROP_MACOS` oder `GIFT_DROP_WINDOWS` gesetzt,
    laeuft `backend.Run` auf dem Main-Thread. Die App ist ein
    `DropDestination` um die Wurzel (400x300), darin ein inneres Textziel.
    `OnDrop` und `OnTargeted` schreiben in einen Kanal.
  - `m.Run` laeuft in einer Goroutine und endet mit `os.Exit`.
  - Jede Erwartung hat ein Zeitlimit von 10 s.
  - Ohne Variable laeuft nur `m.Run`.
- X11 im Container. Die XDND-Quelle ist eine eigene purego-Bindung nur
  fuer den Test, in `droptest/xdnd_source_linux_test.go`; `clipboard` wird
  dafuer nicht umgebaut. Gebunden sind `XOpenDisplay`, `XInternAtom`,
  `XCreateSimpleWindow`, `XSetSelectionOwner`, `XSendEvent`, `XNextEvent`,
  `XChangeProperty`, `XQueryTree`, `XGetWindowProperty`, `XWarpPointer` und
  `XFlush`, mit `XEvent` als `[192]byte` wie in `clipboard_x11.go`.
  - Die Quelle findet gifts Fenster als Kind der Wurzel mit `XdndAware`.
    Xvfb hat keinen Fenstermanager.
  - Sie setzt den Zeiger per `XWarpPointer` und schickt dann Enter (Typen
    inline), Position und Drop. Sie wartet auf `XdndStatus`, beantwortet
    `SelectionRequest` mit der URI-Liste und wartet auf `XdndFinished`.
  - Die URIs: ein Name mit Leerzeichen, einer mit Umlaut
    (prozentkodiert), ein Ordner, eine Datei in einem anderen Ordner und
    `smb://host/share/x`. Die echten Dateien kommen an, `smb:` nicht.
  - Ein zweiter Fall ohne `XWarpPointer`, mit dem Zeiger ausserhalb des
    Fensters, prueft die Regel fuer das fensterweite Ziel.
  - Aufruf, der erlaubte Downloads einschliesst (Image und apt):

  ```
  docker run --rm --platform linux/arm64 -v "$PWD":/src \
    -v "$(go env GOMODCACHE)":/go/pkg/mod:ro -w /src \
    -e GOFLAGS=-mod=mod -e GOPROXY=off -e GOTOOLCHAIN=local \
    -e CGO_ENABLED=0 -e GIFT_DROP_X11=1 golang:1.27-bookworm sh -c \
    'apt-get update -qq && apt-get install -y -qq xvfb xauth libgl1 \
     libgl1-mesa-dri libx11-6 libxcursor1 libxext6 libxi6 libxinerama1 \
     libxrandr2 libxrender1 && xvfb-run -a -s "-screen 0 1024x768x24" \
     go test ./backend/ebiten/droptest -run X11 -v -count=1'
  ```

  - Zuerst kommt ein Rauchtest im selben Container mit einem bestehenden
    Test, `go test -tags giftgpu ./backend/ebiten -run <ein GPU-Test>`.
  - Scheitert fakecgo, wird mit `CGO_ENABLED=1` wiederholt, und das wird
    festgehalten.
  - Gibt es `golang:1.27-bookworm` nicht, nimmt der Test `golang:1.27`.
- macOS, `GIFT_DROP_MACOS=1 go test ./backend/ebiten/droptest -v
  -count=1`:
  - Ein Fake-`NSDraggingInfo` ist eine per `objc.RegisterClass`
    angelegte NSObject-Unterklasse. Sie bietet `draggingPasteboard`,
    `draggingLocation` (Struct-Rueckgabe, purego v0.11 auf darwin/arm64),
    `draggingSourceOperationMask` und `draggingSequenceNumber`. Das
    Pasteboard kommt von `pasteboardWithUniqueName` und wird danach mit
    `releaseGlobally` freigegeben.
  - Der Test ruft die Methoden in der Reihenfolge von AppKit auf der
    echten View auf, mit Ebitens eigenen Methoden: `draggingEntered:`,
    dreimal `draggingUpdated:` ueber Frames, `performDragOperation:`,
    `concludeDragOperation:`, `draggingEnded:`. Ein zweiter Fall ist
    `draggingUpdated:` gefolgt von `draggingExited:`.
  - Die Faelle: Dateien; ein Finder-artiges Pasteboard mit Datei-URL und
    Pfad als Text; Text; eine Adresse.
  - Geprueft wird:
    - jede Datei kommt genau einmal an;
    - Arten, Items, Verlassen und Position;
    - `respondsToSelector:` fuer die vier Methoden auf der echten,
      KVO-getauschten View;
    - `registeredDraggedTypes` enthaelt die drei UTIs.
  - Ein M3-Fall mit `GIFT_DROP_NATIVE=0` geht ueber Ebitens
    `performDragOperation:` allein.
  - Optional und nie blockierend, wenn `CGPreflightPostEventAccess()` wahr
    ist: ein Hilfsprozess startet eine echte `NSDraggingSession` aus
    eigenem Fenster und bewegt die Maus per `CGEventPost` ueber gifts
    Fenster. Sonst wird der Fall mit einer Meldung uebersprungen. Sind
    Computer-Use-Werkzeuge da, kommen Finder, Safari und TextEdit dazu.
- Windows, `//go:build windows`, `GIFT_DROP_WINDOWS=1`, beim Nutzer:
  - Der Test ruft die Vtable-Slots von gifts Ziel direkt per
    `syscall.SyscallN` auf, mit gepacktem `POINTL`, mit `SHCreateDataObject`
    fuer echte Dateien und einem eigenen Text-`IDataObject`.
  - Ein zweites `RegisterDragDrop` auf dasselbe HWND muss
    `DRAGDROP_E_ALREADYREGISTERED` liefern.
  - Aufruf: `set GIFT_DROP_WINDOWS=1 && go test ./backend/ebiten/droptest
    -run Windows -v`.

### Schritte

| Schritt | Inhalt | Abnahme |
|---------|--------|---------|
| M0 | Ausgangslage, kein Commit | `go test ./...` und `go test -tags giftdebug ./...` gruen; `CGO_ENABLED=0 go build ./...` fuer linux/amd64, linux/arm64, windows/amd64, windows/arm64 und js/wasm gruen (windows/386 bricht schon heute in `weather/grib2`, kein Ziel); freebsd/amd64 mit `-gcflags=github.com/ebitengine/purego/internal/fakecgo=-std` nur als Pruefung der Plattformgrenze, entfaellt, wenn es schon in M0 bricht |
| M1 | Kern: Typen, `EventKind`s, `IsDrag`, `EventContext.Drop`, `Element.DropTarget`, `Interaction.DropTargeted`, Sitzung, `App.DragOver/DragLeave/Drop/DropAccepted/HasDropTargets/SetDropCapabilities/NodeDropTargeted`, `BuildContext`/`Context.DropCapabilities`, Notice `noticeDragLeave`. gifttest: `h.DragOverAt(p, kinds)`, `h.DragLeave()`, `h.DropAt(p, d) bool`, `n.DragOver(kinds)`, `n.DropOnto(d) bool`, `n.AssertDropTargeted()`, `n.AssertNotDropTargeted()` (steigen zum naechsten Knoten mit `NodeDropTargeted`, je `beginInput` und `Settle`). giftauto in `auto/input.go`: `dragOver`, `drop`, `dragLeave` mit den Feldern `kinds`, `files`, `urls`, `dropText`; `dropTargeted` in `/tree` | Tests: innerstes Ziel gewinnt; Ablehnung geht hinauf; Vorfahre bekommt nur `EventDrop`; Modal-Scrim und Sheet ueber Wurzelziel lehnen ab; Popover ist kein Ziel; versteckt und deaktiviert waehrend des Drags bekommen Verlassen; ausgehaengt ohne Ereignis; Verlassen nach Drop und bei Abbruch; Drop ohne Sitzung; Position ausserhalb des Fensters; Hover ruht waehrend der Sitzung; Scrollen unter stehendem Drag wechselt das Ziel; Zielknoten ohne Zeiger-Interactor laesst Hover der Eltern; `DragOver` ohne Allokation; `auto/server_test.go` fuer die drei Schritte |
| M2 | `ui.DropDestination` mit allen Modifiern, Hervorhebung, Showcase `internal/showcase/drop_destination.go` (`Name: "drop-destination"`, `Group: "basic"`, `Input` mit `dragOver` auf das innere Ziel) | Tests in `ui/drop_test.go`: Arten filtern; Finder-artiger Drop mit Datei und Text landet beim aeusseren Dateiziel; lokale Position; `OnTargeted` paarig; `Disabled`. Golden `drop-destination-targeted-light` und `-dark`: erzeugen mit `GIFT_UPDATE_GOLDEN=1 go test -tags giftgpu ./ui -run DropDestination`, pruefen ohne Variable. Die bestehenden Kitchen-Sink-Tests laufen unveraendert mit einer `DropDestination` um die Wurzel |
| M3 | Backend: `drops_on/off.go`, `pollDrops`, Pfade aus dem `fs.FS`, Fensterregel, `SetDropCapabilities`, Testpaket `droptest` mit `TestMain` | Bruecken-Test in `backend/ebiten` mit echtem Ebiten-`fs.FS` (Dateien aus zwei Ordnern, ein Ordner, ein `os.Stat`-Fehler in der Mitte); `AllocsPerRun` auf `poll` ohne Drop; X11-Ende-zu-Ende im Container wie oben; `GIFT_DROP_MACOS=1 ... -run MacEbitenPath` |
| M4 | `drop_darwin.go` | macOS-Test wie oben, alle Faelle; M1 bis M3 weiter gruen |
| M5 | `drop_windows.go`, Test `droptest/windows_test.go` | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet ./backend/ebiten/...` und dasselbe fuer arm64; `GOOS=windows GOARCH={amd64,arm64} go test -c -o /dev/null ./backend/ebiten ./backend/ebiten/droptest`; Laufzeittest beim Nutzer |
| M6 | `cmd/example-drop` (zeigt `DropCapabilities`, die letzten Drops mit Art, Pfad, Groesse, und ein inneres Textziel); System-Seite `cmd/example-kitchensink/drop.go` nach `tray.go`; Doku `content/docs/components/basic/drop-destination/index.md`, `content/docs/concepts/drag-and-drop.md`, `content/docs/examples/example-drop/index.md`; `exampleShots`-Eintrag mit einem `drop`-Schritt; `go run ./docs/apigen`; `go run ./docs/capture -only drop-destination,example-drop`; neuer Abschnitt `## Ebitengine upgrades` (Englisch) in `docs/MAINTAINING.md`; Ergebnisse in diesem Abschnitt | `go test ./docs/...` gruen; Hugo per `docker run --rm -v "$PWD/docs/gift.dev":/src -w /src hugomods/hugo:exts hugo --minify`, ein Fehlschlag nur als Notiz (wie Abschnitt 40) |
| M7 | Gesamtpruefung | wie M0; dazu `go test -tags giftgpu ./ui ./gifttest ./backend/ebiten`, `go test -tags giftauto ./auto/...`, `GIFT_DROP_MACOS=1 go test ./backend/ebiten/droptest -v -count=1`, der Container-Test; Abnahmeliste fuer den Nutzer |

Pruefpunkte fuer Ebiten-Upgrades (`docs/MAINTAINING.md`):
- `GLFWContentView` ohne eigene `draggingUpdated:`, `draggingExited:`,
  `concludeDragOperation:` und `draggingEnded:`;
- `performDragOperation:` liefert YES;
- Klasse `GLFW30` mit `WS_EX_ACCEPTFILES`, kein dauerhaftes MTA auf dem
  Main-Thread;
- `virtualDirFileInfo.Sys()` ist nil, und das Verhalten von
  `virtualDir.ReadDir`;
- `parseUriList`;
- `RunOnMainThread` im Mehrthread-Modus.

Die Reihenfolge baut von innen nach aussen:
- Kern und View lassen sich ohne Fenster testen und legen die API fest,
  bevor eine Plattform sie befuellt.
- M3 bringt Dateien auf allen Systemen auf einmal; ab dort ist die
  Funktion nutzbar.
- macOS kommt vor Windows, weil es kleiner ist und hier geprueft werden
  kann.

Commits:
- M0 hat keinen Commit.
- M1 bis M6 bekommen je einen Commit: `feat(gift): …`, `feat(ui): …`,
  `feat(backend): …`, `feat(backend): … macOS`, `feat(backend): … Windows`
  und `docs: …`.
- Die Commits sind englisch, mit einem Rumpf wie in b709269 und dem
  Trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Jeder Commit fuehrt diesen Abschnitt nach. M7 endet mit `docs(plan): …`.
- Kein Push ohne Ruecksprache.

Abnahme durch den Nutzer nach M7 (hier nicht pruefbar). Gestartet wird
jeweils mit `go run ./cmd/example-drop`.
- macOS: Finder, ein Link aus Safari, Text aus TextEdit, hinein- und
  wieder hinausziehen.
- Windows 11: der Laufzeittest; Explorer, ein Link aus Edge, Text aus
  Word; einmal als Administrator (nur Dateien, ohne Hervorhebung).
- GNOME Wayland und Xorg mit Nautilus.
- KDE Wayland und X11 mit Dolphin, darunter ein Ordner und eine Datei von
  einem `smb:`-Ort.
- Unter Wayland zusaetzlich: trifft der Drop die richtige Flaeche? Der
  Zeiger dort ist unbelegt, siehe oben.

### Entscheidungen

- Kein Fork und kein Patch von Ebiten. Native Schichten ergaenzen nur,
  wo das ohne Ersetzen von Ebitens Methoden geht: unter macOS durch
  Hinzufuegen, unter Windows durch ein OLE-Ziel, das `WM_DROPFILES`
  vorgeht.
- Linux bleibt bei Dateien, siehe oben. Keine Erkennung des Desktops.
- `Element.DropTarget` ist ein eigener Interactor und kein Bit, damit
  eine Ablageflaeche Hover und Druck der Eltern nicht abfaengt (anders als
  `ContextMenu`).
- Kein Zeiger in `Event`; die Daten kommen ueber `EventContext.Drop`.
- Pfade statt `fs.FS` in der API: ueber alle Quellen gleich.
- Keine geratene Hervorhebung unter Linux: ohne Signal ist eine
  Mausbewegung nicht von einem Drag zu unterscheiden.

### Nicht in diesem Abschnitt

- Ziehen aus gift heraus und Ziehen innerhalb der App.
- Verschieben und Verknuepfen.
- Versprochene und virtuelle Dateien.
- Das Flatpak-Portal (`application/vnd.portal.filetransfer`). Ist die App
  selbst kein Flatpak, reichen die Pfade unter `/run/user/UID/doc`.
- Bilddaten ohne Datei (Browser).
- Automatisches Scrollen am Rand waehrend des Drags.
- Ablegen in `TextField` und `TextArea`.
- Verlassen und Text unter Linux (upstream).

- Quellen: glfw#1898; SDL3 `SDL_windowswindow.c`, `SDL_waylanddatamanager.c`;
  Mutter `src/wayland/meta-xwayland-dnd.c`; KWin `src/xwayland/drag_wl.cpp`;
  learn.microsoft.com (UIPI und Drag and Drop, Patrick Kennedy);
  developer.apple.com (NSDraggingDestination, NSFilePromiseReceiver);
  SwiftUI `dropDestination(for:action:isTargeted:)`; pub.dev desktop_drop.

### Ergebnisse

Umgesetzt in den Commits ab 39a4e6c (`git log 39a4e6c..`):
Kern, `ui.DropDestination`, Ebiten-Pfad, macOS- und Windows-Schicht,
Beispiel, Kitchen-Sink-Seite, Doku, dazu zwei Runden Review mit
gegenpruefenden Agenten und deren Korrekturen.

Geprueft:
- `go test ./...` gruen; `go test -tags giftdebug ./...` bis auf
  `ui.TestTheGateInventoryIsComplete`, das schon in M0 mit denselben zwoelf
  Eintraegen scheiterte (nicht von diesem Abschnitt); `go test -tags
  giftauto ./auto/...` gruen.
- `CGO_ENABLED=0 go build ./...` fuer linux/amd64, linux/arm64,
  windows/amd64, windows/arm64 und js/wasm, freebsd/amd64 mit dem
  fakecgo-Flag; `go vet` und `go test -c` von `backend/ebiten` und
  `droptest` fuer windows/amd64 und arm64.
- X11 Ende zu Ende im Container (`golang:1.27-trixie`, weil lokal
  vorhanden; `CGO_ENABLED=0` genuegte): Dateien mit Leerzeichen und
  Umlaut, ein Ordner, eine Datei aus einem zweiten Ordner kommen an,
  `smb:` nicht; ein Drop mit dem Zeiger ausserhalb des Fensters erreicht das
  fensterweite Ziel. Nach den Review-Korrekturen erneut gruen.
- macOS am echten Fenster (06.11.2026, macOS 27.2): `GIFT_DROP_MACOS=1 go
  test ./backend/ebiten/droptest -v -count=1` gruen fuer die vier
  hinzugefuegten Methoden auf der KVO-getauschten View, die drei
  registrierten UTIs, Dateien mit Umlaut und Ordner genau einmal an der
  richtigen Stelle, den Finder-artigen Drag beim Dateiziel, Text und
  Adresse beim inneren Ziel, Verlassen ohne Drop und die Ablehnung von Text
  ueber dem Dateiziel (`draggingUpdated:` antwortet None); mit
  `GIFT_DROP_NATIVE=0 ... -run MacEbitenPath` Ebitens Pfad allein. Die
  Pfade kommen ueber `fileSystemRepresentation` zerlegt (NFD), wie bei
  Ebiten; der Test vergleicht deshalb Dateien, nicht Bytes.
- `go test -tags giftgpu ./ui ./gifttest ./backend/ebiten` gruen, mit den
  neuen Goldens `drop-destination-targeted-light/-dark`; die
  Bildschirmfotos der Doku sind mit `docs/capture` aufgenommen; Hugo 0.164
  (per `go install`, wie in `docs/MAINTAINING.md`) baut die Seite ohne
  Fehler und Warnungen. Das Image `hugomods/hugo:exts` enthielt nur 0.154
  und scheitert an `hugo.Data`, unabhaengig von diesem Abschnitt.
- Nicht gemacht: der optionale echte `NSDraggingSession`-Fall per
  `CGEventPost` und Drags aus Finder, Safari und TextEdit; sie stehen in der
  Abnahmeliste.

Abweichungen vom Entwurf:
- Die Einheit der nativen Positionen ist die von Ebitens Cursor in gifts
  Layout, also physische Pixel: macOS Punkte mal `backingScaleFactor`,
  Windows `ScreenToClient` ohne Teilen durch den Skalierungsfaktor.
- `DropInfo.Live` kam dazu: ohne Live-Sitzung erfindet der Kern Betreten
  und Verlassen um den Drop, damit das Ziel ueber die Arten entscheidet;
  `ui.DropDestination` meldet sie dann nicht an `OnTargeted`.
- Die Antwort an das System gehoert zur laufenden Sitzung (Zaehler in der
  Queue), nicht zur vorigen. Ebitens Meldung wird bei aktiver nativer Schicht
  die Schonfrist lang festgehalten und nur zugestellt, wenn keine native
  kommt (Quellen, die nur `WM_DROPFILES` kennen).
- Der Windows-Test nutzt ein eigenes `IDataObject` fuer alle drei Arten
  statt `SHCreateDataObject`; `IDropTargetHelper` ist nicht umgesetzt.
- `RevokeDragDrop` laeuft nach dem Spielende und wird bei einem Fehler nur
  protokolliert, weil Ebiten das Fenster dann schon zerstoert haben kann.
- `HasDropTargets` zaehlt eingehaengte, aktivierte Ziele; versteckte
  Vorfahren zaehlen nicht mit.
- Unter `NoMouse` kommen auch die Live-Ereignisse an (anders als oben
  unter "Backend" geplant): ein Drag aus einer anderen Anwendung ist ein
  Ereignis des Systems, kein Abfragen der Maus. `DropCapabilities.Live` ist
  mit nativer Schicht immer wahr; sonst zeigte das Doku-Bild, das mit
  `NoMouse` aufgenommen wird, eine Hervorhebung neben dem Satz, es gebe
  keine.

Beim Nutzer: der Windows-Laufzeittest und die Abnahmeliste oben.

## 50. Skalierung per Benutzerkonfiguration

Anlass (17.11.2026): Unter GNOME 46 mit nativer Skalierung fuer
XWayland-Clients kommt die Xft.dpi eines 2x-Displays nicht an. Ebitengine
und der eigene Xft-Leser sehen 1, jedes gift-Fenster ist halb so gross.

- `~/.wdygift/config.json` mit `{"scale": 2}`: gilt fuer alle
  gift-Anwendungen dieses Benutzers und hat Vorrang vor dem Monitor und vor
  `Config.Density`. Gelesen einmal beim Start von `backend/ebiten.Run`;
  gerundet wie jede Dichte (`RoundDensity`), erlaubt 1 bis `MaxDensity`.
  Kaputtes JSON oder ein Wert ausserhalb wird geloggt und ignoriert, eine
  fehlende Datei still.
- Das Fenster oeffnet mit Width x Height logischen Pixeln bei dieser Dichte:
  unter X11 ist der Faktor, den GLFW beim Start nimmt, vorher bekannt
  (Xft.dpi, sonst 96), also wird die Fenstergroesse umgerechnet. Auf macOS
  und Windows ist er vor der Schleife nicht lesbar; dort bleibt die Groesse.
- Ein Workaround, bis der Desktop die Skalierung richtig meldet. Weitere
  Schluessel in der Datei werden ignoriert.

## 51. Farbmanagement und RAW-Entwicklung in purem Go

Anlass (21.11.2026): Der Bildsupport soll farbrichtig werden (ein CMS wie
LittleCMS), RAWs so entwickeln, dass die in der Kamera gewaehlten
Einstellungen gelten (Testkamera Sony A7 III, z. B. Schwarzweiss mit
eigenem Kontrast), und spaeter Filmsimulationen bekommen, die auf JPEGs und
bei RAWs vor dem Tonemapping auf dem ganzen Tonwertumfang wirken. Alles ohne
cgo, CMS und RAW-Entwicklung in purem Go.

Recherche (vier Teile: CMS, RAW-Dekodierung, Kamera-Looks, lightcraft):

- Ebitengine kennzeichnet die Metal-Ebene ohne Angabe als Display P3; gift
  malt sRGB. Auf jedem Mac mit P3-Panel war alles zu satt.
- CMS: kovidgoyal/imaging `prism/meta/icc` (MIT, nur Standardbibliothek)
  setzt ICC v2/v4, LUT-Profile, die vier Intents und BPC nach lcms um, aber
  pro Pixel in float und auf sRGB als Ziel zugeschnitten. golittlecms ist
  ein vollstaendiger, sehr junger Port (nur als Pruefstein). Gebackene
  Kernel (Matrix mit Kurven, Tetraeder-CLUT 33^3) schaffen 24 MP in 14 bis
  39 ms auf 10 Kernen.
- RAW: keine reife Go-Bibliothek. ARW der A7 III: unkomprimiert oder cRAW
  (32er-Bloecke, 11-Bit max/min, 7-Bit-Deltas, Kurve aus 0x7010);
  Weissabgleich und Pegel im XOR-verschluesselten SR2SubIFD; Vorschau
  1616x1080. dcraw (ausser Foveon) ist frei, LibRaw/rawspeed (LGPL) und
  RawTherapee/darktable/ART (GPL) nur als Lektuere. Adobes DCP-Profile und
  fremde Film-LUTs werden nicht ausgeliefert, nur die des Nutzers geladen.
- Lightroom wendet bei Sony nur das Kamera-Profil an (Camera Monochrome
  usw.), nicht die +-3-Stufen von Kontrast, Saettigung, Schaerfe und nicht
  DRO; bei Fuji die Filmsimulation, nicht Koernung, Color Chrome, Lichter/
  Schatten. Die MakerNote hat alles davon (Sony 0xb020, 0x2004 bis 0x2006,
  0xb025; Fuji 0x1401, 0x1003, 0x1040 ff.).
- lightcraft (Rust, MIT/Apache): linear Rec.2020 in f32, DNG-Farbmodell,
  Matrizen aus spektralen Daten (rawtoaces-data, Apache), und ein Abgleich
  jeder Datei mit ihrer eingebetteten Vorschau (3x3, HSV-Resttabelle,
  Tonkurve ueber Quantile, Pruefung an zurueckgehaltenen Pixeln). Ein
  Schwarzweiss-JPEG gibt nur die Tonkurve, das ist der In-Camera-Kontrast.

Stufen:

0. Die Ebitengine-Ebene als sRGB kennzeichnen (`runOptions`).
1. F1, CMS-Kern `cms`: ICC lesen und schreiben (v2/v4, Matrix/TRC, Grau,
   lut8/lut16/mAB/mBA, curv/para), PCS XYZ und Lab, Bradford, Intents
   perceptual, relativ mit BPC, absolut; Transformationen gebacken als
   Matrix mit Kurven oder Tetraeder-CLUT; eingebaute Profile sRGB, Display
   P3, Adobe RGB, ProPhoto, Rec.2020. Grundlage prism/meta/icc (MIT, mit
   Namensnennung), Pruefung gegen lcms2.
2. F2, Pipeline farbrichtig: Farbangaben aus JPEG (APP2, EXIF R03), PNG
   (cICP, iCCP, sRGB, gAMA/cHRM) und WebP lesen, nach dem Skalieren in den
   Arbeitsfarbraum rechnen, Farbraum im Cache-Schluessel, Profil beim
   Export einbetten.
3. R1, ARW und DNG erkennen: TIFF/EP, Vorschau als Thumbnail, MakerNote
   (Creative Style, Stufen, DRO, Weissabgleich), SR2-Entschluesselung.
4. R2, Rohdaten: ARW unkomprimiert und cRAW, DNG (LJ92, Deflate, Kacheln);
   Pegel, Weissabgleich, Lichterrekonstruktion, Demosaic (halbe Groesse,
   RCD nach dem Paper), float32 in Kacheln.
5. R3, Farbe und Tonwerte: DNG-Farbmodell mit zwei Lichtarten, Matrizen aus
   DNG oder der dcraw-Tabelle, DCPs des Nutzers, Arbeitsraum linear
   Rec.2020, ein Tonemapping zur Anzeige, Prozessversion.
6. R4, Kameratreue: Creative Style schaltet Schwarzweiss, +-3 als eigene
   Stufen, Abgleich mit der Vorschau; Standard ist kameratreu, neutral die
   Alternative.
7. F3, Display und weiter Farbraum: macOS P3 als Arbeitsraum, Windows ohne
   Advanced Color und X11 das Displayprofil in einem GPU-Durchgang, Wayland
   nichts; Override in `~/.wdygift/config.json`.

Spaeter: Filmsimulationen als Look-Stufe vor dem Tonemapping (Matrix,
HSV-Tabelle, Tonkurve, dazu Koernung und Color Chrome als eigene
Operatoren); JPEGs ueber die inverse Tonkurve in dieselbe Kette.

Stand Stufe 0 und F1 (21.11.2026):

- Stufe 0: `runOptions` setzt `ColorSpace: ColorSpaceSRGB`. Vorher zeigte
  ein MacBook (P3-Panel) reines sRGB-Rot als (255, 0, 0) des Panels, richtig
  ist etwa (234, 51, 35). Geprueft per Bildschirmfoto vor dem Fix und im
  Ebitengine-Code (NewMetalLayer mit kCGColorSpaceSRGB) danach.
- F1: Paket `cms`, eigener Code im Stil von gift; die Regeln von LittleCMS
  wie prism/meta/icc sie uebertraegt (NOTICE). Profile v2/v4 fuer RGB,
  Gray, CMYK ueber XYZ oder Lab; lut8, lut16, mAB/mBA; curv/para; vier
  Intents; BPC mit Schwarzpunkt-Erkennung inklusive Adobes Algorithmus fuer
  Drucker und erzwungenem BPC bei v4-Zielen (perceptual, saturation);
  absolut mit Medienweiss. Eingebaut: sRGB, Display P3, Adobe RGB,
  ProPhoto, Rec.2020, linear sRGB/Rec.2020, sGray; Schreiber fuer v4.3.
- Gebacken: zwei Matrixprofile als Kurventabellen und Matrix (Ausgabe
  ueber Wurzel-Index, weil inverse Gammas bei Schwarz steil sind), sonst
  CLUT 49^3 (CMYK 17^4) mit Pre- und Post-Linearisierung wie LittleCMS.
  33^3 war in einigen Faellen schlechter als LittleCMS' eigene optimierte
  Tabellen; 49 enthaelt jedes 9er/13er/17er/25er-Gitter.
- Pruefstein: Pillow mit LittleCMS 2.17 in einer venv,
  `cms/testdata/littlecms.py` schreibt `littlecms.json` (exakter Weg von
  LittleCMS und wie weit dessen Optimierung davon abweicht). Synthetische
  Profile in `testdata/profiles` (CMYK lut16 v2 Lab mit Papierweiss und
  Tintenlimit, RGB mAB/mBA v4, RGB lut8 v2, Gray mit eigenem Weiss), auf
  dem Mac zusaetzlich die Profile von macOS und die Testprofile aus
  kovidgoyal/imaging. Ergebnis: `Color` in allen Faellen auf +-1 an
  LittleCMS; `Pixels` nie schlechter als LittleCMS optimiert (dort bis 178
  bei jpegli.icc, 19 bei Gray-LUTs, 17 bei cmyk.icc).
- Robustheit: Fuzz-Test ueber Parser und Transformationen in beiden
  Richtungen; Tabellengroessen gegen Ueberlauf geprueft, Indizes NaN-fest,
  Kurven ueber 65535 Stuetzstellen abgelehnt, Umkehrtabellen erst bei
  Bedarf und fuer monotone Kurven per binaerer Suche.
- Tempo (M5, ein Kern): 8 Bit Matrix 8,6 ms je Megapixel, CMYK-Tabelle
  38 ms, Backen einer Tabelle 3,6 ms.

Stand F2 (21.11.2026):

- `asset.ReadProfile` liest, was ein Bild ueber seine Farben sagt: JPEG
  ICC in APP2 (auch ueber mehrere Segmente), sonst EXIF Adobe RGB
  (ColorSpace 0xFFFF mit Interop-Index R03, oder ColorSpace 2; 1 gewinnt);
  PNG cICP > iCCP > sRGB > gAMA/cHRM (PNG 3. Ausgabe), cICP-Primaries
  1/4/5/6/7/9/11/12/22 und Transfers 709/2.2/2.8/linear/sRGB, PQ und HLG
  fallen durch; gAMA 1/2.2 ohne cHRM gilt als sRGB; iCCP auf 8 MiB
  begrenzt; WebP ICCP. Graue Bilder bekommen Gray-Profile, RGB-Profile auf
  grauen Pixeln gelten als neutrales RGB.
- Pipeline: Profil pruefen (passt es zu den gespeicherten Pixeln?),
  Transformation nach sRGB perceptual, je Profil (SHA-256) einmal gebacken
  und LRU-begrenzt auf 16. Umrechnung nach dem Skalieren auf dem Thumbnail;
  CMYK und 16 Bit vorher in voller Groesse, parallel in Baendern, mit
  Reservierung im Decode-Budget. Kaputte oder unpassende Profile: Debug-Log
  und sRGB. `ProcessingVersion` 2, `Stats.Converted`.
- Fast-sRGB: macOS' sRGB Profile.icc und sRGB2014 sind fuer `cms` keine
  Identitaet (bis 0,45 Stufen Abweichung), aendern aber keinen einzigen
  8-Bit-Wert (alle 16,7 Mio. geprueft). Eine neue Transformation, die auf
  einem Gitter jeder fuenften Stufe (140 608 Farben) nichts aendert, wird
  deshalb nicht angewendet.
- `cms.Pixels`: deckende Bloecke vormultiplizierter 8-Bit-Pixel nehmen den
  schnellen Matrix-Pfad (25 -> 13,6 ns je Pixel).
- `asset.EmbedProfile` schreibt ein Profil in JPEG (APP2 nach JFIF/EXIF)
  und PNG (iCCP nach IHDR) und entfernt widersprechende Angaben.
- Pruefung: CMYK-JPEG aus Pillow (`asset/testdata/cmyk.py`) mit dem
  synthetischen CMYK-Profil trifft LittleCMS auf +-2; 16-Bit-PNG linear
  zeigt, dass vor dem Skalieren gerechnet wird (7 statt 13); Fuzz ueber
  Lesen und Einbetten 4,5 Mio. Laeufe ohne Befund.
- Tempo (M5): Thumbnail 512 px Adobe RGB 2,4 ms, ueber CMYK-Tabelle 6 ms;
  24 MP CMYK in voller Groesse 116 ms, 16 Bit 52 ms (zehn Kerne). Pi 5:
  7 ms, 25 ms, 766 ms und 327 ms (vier Kerne).

Nicht in F2: ein waehlbarer Arbeitsfarbraum (kommt mit F3, dann auch im
Cache-Schluessel), WebP-Schreiben, eXIf in PNG, TIFF.

Stand F3, Teil A: macOS malt in Display P3 (22.11.2026):

- Arbeitsraum: `ebiten.WorkingSpace` ist auf macOS und iOS Display P3,
  sonst sRGB; `"display": "srgb"` in `~/.wdygift/config.json` schaltet auf
  sRGB zurueck. `Run` kennzeichnet die Metal-Ebene damit
  (`runOptions(cfg, space)`) und gibt ihn dem Renderer
  (`Renderer.SetWorkingSpace`, nur sRGB und P3).
- Farben der Anzeigeliste bleiben sRGB und werden im Backend umgerechnet,
  an der einen Stelle, die jede Operation durchlaeuft (`drawOps`), dazu
  Verlaufsende, Glas-Toenung und Dreiecks-Ecken. Grau ist in beiden Raeumen
  dieselbe Zahl und geht unveraendert durch. Matrix aus `cms` gelesen (auf
  1e-4 die veroeffentlichte), Memo mit 256 Eintraegen: 1,9 ns je Treffer,
  112 ns sonst, keine Allokation.
- Texturen: `render.Pixels.Space` (nil = sRGB); `TextureCache.writeRows`
  rechnet Fremdes beim Upload um, in Baendern bis 4 MiB, grosse auf allen
  Kernen (512x512: 0,8 ms auf zehn Kernen, 2,1 ms auf einem).
  `TextureStats.Converted`.
- Pipeline: `asset.Config.Space`, Thumbnails gleich in P3 in den Workern
  (auch unmarkierte sRGB-Bilder; Grau bleibt, ein P3-Profil aus der Datei
  aendert nichts). Raum im Cache-Schluessel (`Key.Space`, Hash des
  Profils), fuer sRGB leer: die Dateinamen bestehender Caches bleiben
  (im Test festgenagelt). `Thumbnail.Space`; `ui/image.go` reicht ihn an den
  Upload. Die Beispiele setzen `Space: backend.WorkingSpace(nil)`.
- Video: beide Shader bekommen eine breite Variante (Kurve, Matrix, Kurve),
  aus derselben Quelle erzeugt und nur in P3 kompiliert; der Pi behaelt
  seine Shader.
- Screenshots der Automation werden nach sRGB zurueckgerechnet.
- Pruefung: GPU-Tests auf dem Mac (Metal): sRGB-Rot ist (234, 51, 35),
  Grau bleibt, sRGB-Bild umgerechnet, P3-Bild nicht, Video auf beiden
  Wegen. Kitchensink im echten Fenster in P3 und in sRGB, Screenshots
  verglichen: 99,7 % gleich, 11 000 Pixel eine Stufe, gut 900 bis zu acht
  Stufen, alle an Textkanten auf farbigen Knoepfen (Kantenglaettung mischt
  in P3-Zahlen).

Stand F3, Teil B: Displayprofil unter X11 und Windows (22.11.2026):

- `displayPass`: der Frame bleibt sRGB und wird in der Kopie aufs Display
  umgerechnet (`directGame.DrawFinalScreen`, sonst
  `eb.DefaultDrawFinalScreen`); unter `DirectToScreen` nimmt ein
  umgerechneter Frame den Offscreen-Weg. Das Profil wird alle zwei Sekunden
  aus `LayoutF` gelesen (Hauptthread), eine Aenderung zeichnet einen Frame.
- Matrixprofile (fast alle Displays) exakt im Shader `displayshaper.kage`:
  sRGB-Kurve, Matrix, Umkehrkurven aus einer Tabelle von 1025 Eintraegen
  ueber der Wurzel des linearen Lichts; dafuer exportiert `cms` jetzt
  `Transform.Shaper`. Tabellenprofile ueber `display.kage`: 3D-Tabelle 33^3,
  Stuetzstellen bei (i/32)^2, tetraedrisch interpoliert. Ein Profil, das
  keinen 8-Bit-Wert aendert, kostet nichts.
- Warum nicht alles ueber die Tabelle: das von macOS aus EDID gemachte
  Profil des externen Monitors (Matrix, Kurven mit 1024 Eintraegen) lag mit
  ihr bis 7 Stufen (33) bzw. 4 (49) daneben, bei gesaettigten Farben, deren
  Kanal am Display gegen null geht, wo die Umkehrkurve keine endliche
  Steigung hat. Mit dem Shader: hoechstens eine Stufe.
- In Kage adressiert der Pixel-Modus jedes Quellbild in den Koordinaten
  von Bild 0; `imageSrc1Origin()` dazuzuzaehlen las auf dem Mac vier Texel
  daneben.
- X11: `_ICC_PROFILE` bzw. `_ICC_PROFILE_n` des Root-Fensters ueber
  libX11 (purego, eigene Verbindung, `x11Conn` mit dem Xft-Leser geteilt),
  Index des Monitors in Ebitengines Liste. Wayland (`WAYLAND_DISPLAY`):
  nichts. Windows: Fenster der Klasse GLFW30 auf dem Hauptthread,
  `MonitorFromWindow`, `GetICMProfileW` auf einem DC des Monitors; bei
  Advanced Color (HDR oder automatisches Farbmanagement) nichts, geprueft
  ueber `QueryDisplayConfig`/`DisplayConfigGetDeviceInfo`. Strukturgroessen
  per Compile-Zeit-Assertion; auf Windows nicht gelaufen.
- `"display"` in `~/.wdygift/config.json`: `"auto"`, `"srgb"` oder der Pfad
  eines Profils (auch mit `~/`), unter X11, Wayland und Windows.
- Pruefung: GPU-Test auf dem Mac (Metal) und auf dem Pi unter Xvfb
  (Mesa, OpenGL): Matrixprofile (Display P3, Adobe RGB, ProPhoto, auf dem
  Mac die beiden Displayprofile von macOS) hoechstens eine Stufe neben der
  exakten Umrechnung, Tabellenprofil hoechstens zwei neben `cms`. X11-Leser
  auf dem Pi gegen ein privates Xvfb (`GIFT_XVFB=1 xvfb-run`). Unter Xvfb
  weicht das Glas-Golden `glass-full` in 2 Pixeln ab, auch vor F3.

Stand R1: ARW und DNG erkennen (22.11.2026):

- Paket `raw`, pures Go, importiert nur `cms`. `Open(io.ReaderAt, size)`
  liest Verzeichnisse feldweise, ohne die Pixel: `Mosaic` (Groesse,
  Default-Crop in der Active Area, Bits, Kompression, CFA als "RGGB",
  Schwarz je Position des 2x2-Musters, Weiss), Weissabgleich als Faktoren,
  Vorschauen (JPEG ueber 0x201/0x202 oder Streifen, unkomprimiertes RGB),
  `Sony` (Creative Style, Kontrast/Saettigung/Schaerfe, DRO,
  Weissabgleich-Einstellung, Farbtemperatur, Shift, 14 Presets) und
  `DNGColor` (ColorMatrix/ForwardMatrix/CameraCalibration 1 und 2,
  Lichtarten, AnalogBalance, AsShotNeutral/WhiteXY, BaselineExposure).
- SR2: privates Verzeichnis ueber 0xc634, Block 0x7200/0x7201, Schluessel
  0x7221, entschluesselt wie dcraws `sony_decrypt` (NOTICE). Die A7 III
  hat Schwarz (0x7310) und Weissabgleich (0x7313) auch im Klartext im
  Verzeichnis der Rohdaten; WhiteLevel 0xc61d = 16383 stimmt (die
  unkomprimierte Datei clippt dort), 0x787f = 15360 im SR2 nicht.
- Im SR2-Block der A7 III stehen ausserdem, je Stil verschieden: 0x7800
  eine 3x3-Matrix in 1/1024 (Schwarzweiss: Einheitsmatrix mal 1056),
  0x7801 = 19, 38, 7 (Schwarzweiss-Mischung, etwa Rec.601), 0x7805/0x7806
  eine Tonkurve aus 96 Punkten (Eingang linear bis 2^21, Ausgang bis 2^18).
  Das ist vermutlich die JPEG-Engine der Kamera, Stoff fuer R4; R1 liest es
  noch nicht aus.
- `raw.Decoder` erfuellt `asset.Decoder`, `Sniffer` und das neue
  `asset.ProfileReader` (Farbraum der Vorschau aus EXIF bzw.
  PreviewColorSpace), ohne `asset` zu importieren; dekodiert die groesste
  Vorschau (A7 III: 1616x1080). `asset` liest die Orientierung jetzt auch aus
  dem ersten Verzeichnis eines TIFF und `ReadExif` auch TIFF.
  `example-photos` registriert ARW und DNG.
- Testdaten: sechs ARWs des Nutzers (22.11.2026: Schwarzweiss -2/0/-3,
  Portrait mit Auto- und Schatten-Weissabgleich, Landscape ISO 16000,
  Portrait 30 s ISO 640, unkomprimiert ISO 4000; alle DRO Auto, sRGB) vor
  den Rohdaten abgeschnitten (eine mit grosser Vorschau), Name geloescht,
  GPS nach Berlin verlegt: 1,1 MB in `raw/testdata`, neu erzeugt mit
  `GIFT_RAW_FIXTURES`. Die Originale bleiben lokal in `samples/` (per
  `.git/info/exclude` ausgeschlossen). DNG-Test gegen eine im Test gebaute
  Datei, Fuzzing ohne Befund.
- Fuer R4 fehlen noch: Creative Style Standard und Neutral, DRO aus und
  Lv5, Adobe RGB.

Stand R2, Teil A: ARW dekodieren und entwickeln (22.11.2026):

- `File.ReadMosaic`: ARW unkomprimiert (16 Bit LE) und Sony-komprimiert
  (cRAW) wie dcraws `sony_arw2_load_raw`: Bloecke von 16 Byte fuer 16
  Photosites einer Farbe ueber 32 Spalten, 11-Bit-Max/Min, 4-Bit-Positionen,
  7-Bit-Stufen; Kurve aus 0x7010 (ohne Stuetzstellen die Identitaet). Wir
  behalten 14 Bit (dcraws `>> 2` entfaellt): Schwarz 512 passt dann, die
  Kurve reicht bis 17204, geclippte cRAW-Photosites liegen bei 16628. Ein
  cRAW-Block ist in sich geschlossen, darum lassen sich Ausschnitte in
  32er-Spalten herausschneiden (Fixtures). 24 MP: 50 bis 80 ms.
- `File.Develop(Options, sink)`: Kacheln 256x256 mit 12 Photosites Rand,
  float32, auf GOMAXPROCS Workern; Spiegelung an den Datenraendern mit
  gerader Verschiebung (Farbe bleibt). Pegel je Position des 2x2-Musters,
  Weissabgleich (kleinster Faktor 1, also Weiss = der zuerst clippende
  Kanal = 1). `DevelopLinear` sammelt alles (12 Byte/Pixel).
- Lichter: `HighlightsReconstruct` (Standard) schaetzt einen geclippten
  Kanal aus dem Mittel der anderen Farben der 3x3-Nachbarn mal dem
  Verhaeltnis, das die nicht geclippten Bloecke bis zwei neben geclippten
  im ganzen Bild haben; in allen drei geclippt: alle Kanaele auf den
  hoechsten Clip-Pegel (neutral, heller als die Umgebung). `HighlightsClip`
  klemmt global bei 1. Ein lokales Klemmen nur an geclippten Stellen
  verworfen: die Sonne wurde dunkler als ihr Hof. Clip ab 97 % von Weiss,
  weil cRAW nahe Weiss in Stufen bis 3 % quantisiert.
- Halbe Groesse: Rot und Blau je mit 9/3/3/1 Sechzehnteln auf die
  Blockmitte interpoliert, sonst Farbsaeume an jeder Kante.
- RCD nach der Beschreibung von Luis Sanz Rodriguez neu geschrieben
  (Schritte 1 bis 4.3, eps 1e-5). Synthetisch: grau exakt, an Kanten
  mittlerer Fehler 0,0008 gegen 0,0044 bilinear, feine Struktur 0,0024
  gegen 0,012; nur bei voellig unabhaengig schwankenden Kanaelen ist
  bilinear besser (RCD setzt glatte Farbdifferenzen voraus).
- Pruefung an den Kamera-JPEGs: der Crop deckt sich pixelgenau (Korrelation
  der Hochpaesse maximal bei Versatz 0); 100-%-Ausschnitte ohne Labyrinth-
  oder Reissverschlussmuster. 24 MP voll in 450 ms, halb in 130 ms (M3, mit
  Dekodieren).
- Schwarzweiss-Vergleich (Frage des Nutzers): Kamera-JPEGs halbiert als
  Wahrheit, Bayer-Mosaik daraus, Grau mit der Mischung der Kamera 19:38:7
  (SR2 0x7801), PSNR auf Gamma 2.2. A = RCD + Mischung, B = Luminanz
  (R+2G+B)/4 aus dem Mosaik durch Demodulation (Chroma bei (pi,pi) und
  (pi,0)/(0,pi) tiefpassgefiltert, sigma 1,5) plus Mischkorrektur aus der
  geglaetteten Chroma, C = RCD-Luminanz 1:2:1 plus geglaettete
  Mischkorrektur, D = B wo die Chroma glatt ist, C an Farbkanten.
  Ergebnis (dB, A/B/C/D): Wiese 43,8/43,2/44,0/44,5; Landschaft
  34,7/36,8/35,0/35,8; See 45,0/44,4/45,3/45,4; Pflanze vor Lampe
  43,6/37,8/43,4/43,2. B gewinnt bei feiner Textur, verliert an harten
  Farbkanten stark; D meist +0,5 bis +1 dB. Sichtbar bei ISO 640 kaum, bei
  ISO 16000 zeigt B mehr Feinzeichnung und mehr Korn. Fuer R4: Schwarzweiss
  zunaechst mit RCD + Mischung wie die Kamera; D als moegliche Option.

Stand R2, Teil B: DNG-Rohdaten (22.11.2026):

- `readDNGMosaic`: Kacheln oder Streifen, parallel auf allen Kernen;
  unkomprimiert 8 und 16 Bit (Byteordnung der Datei) und gepackt 1 bis 15
  Bit (MSB zuerst, Zeilen auf Bytegrenze), verlustfreies JPEG nach T.81
  (SOF3, bis vier Komponenten, Praediktoren 1 bis 7, Punkt-Transformation,
  Restart-Intervalle als ganze Zeilen, Huffman mit 10-Bit-Tabelle), Deflate
  mit Praediktor 2, 34892, 34893. Die Samples einer Kachel fuellen ihre
  Zeilen der Reihe nach (zwei Komponenten halber Breite = eine Zeile).
  Danach die LinearizationTable. BlackLevelDeltaH/V gehen in die Pegel des
  Entwickelns ein.
- Schutz: Segmente werden gegen die Datei geprueft, bevor alloziert wird;
  unkomprimiert muessen die Daten das Mosaik tragen, komprimiert hoechstens
  1000 Photosites je Byte. Der Fuzzer fand vorher einen cRAW-Block mit
  Maximum und Minimum an derselben Stelle, der ueber sich hinaus las.
- Tests ohne echte DNG: ein LJ92-Encoder nach T.81 im Test (drei
  Huffman-Tabellen, auch Codes ueber 10 Bit, Restarts, Differenz 32768),
  DNGs in jeder Speicherart aus `buildDNGData`. 24 MP LJ92 synthetisch in
  19 ms. Eine echte DNG (Adobe-Konverter, Handy) steht noch aus.
- Nicht unterstuetzt: Gleitkomma-DNG, verlustbehaftetes JPEG, JPEG XL,
  lineare DNG (schon demosaikt, z. B. ProRAW), OpcodeLists (Gain Maps der
  Handys, Objektivkorrekturen).

Stand R3: Farbe und Tonwerte (22.11.2026):

- Farbmodell nach DNG-Spezifikation (`colour.go`): XYZ->Kamera = AB*CC*CM,
  zwei Kalibrierungen linear im Kehrwert der Farbtemperatur gewichtet
  (McCamy aus xy; EXIF-Lichtarten 1 bis 34 auf Temperaturen), Neutral ->
  Weiss per Iteration (halbe Schritte), mit ForwardMatrix FM*D^-1*(AB*CC)^-1,
  sonst Bradford(Weiss->D50)*CM^-1; normiert auf Y = 1 fuer das Neutral.
  CameraCalibration nur bei passender oder leerer Signatur. AsShotWhiteXY
  ergibt den Weissabgleich ueber das Profil.
- `Profile`: aus der DNG (IFD 0, sonst Rohdaten-Verzeichnis), aus der
  Sony-Tabelle (dcraw 9.28 adobe_coeff, D65; Modelle ausgeschrieben statt
  Praefixe, sonst bekaeme die A7 IV die Matrix der A7; SLT mit V) oder als
  `.dcp` ueber `ParseProfile` (Magic 0x4352, "IIRC"/"MMCR"). HueSatMap 1/2
  (mit der Kalibrierung getauscht und gemischt), LookTable, Encoding sRGB,
  ProfileToneCurve (monoton geprueft, Fritsch-Carlson), BaselineExposure-
  Offset. Tabellen: Wert aussen, Farbton, Saettigung innen (wie lightcraft,
  MIT/Apache, gegengelesen), in HSV von linearem ProPhoto; Werte ueber 1
  werden nur gesenkt. Unbekannte Kamera: `ErrUnsupported`. Drei Lichtarten
  (DNG 1.6) als die ersten zwei, DefaultBlackRender nicht angewendet.
- Pipeline (`render.go`): Kamera -> ProPhoto (Tabellen, Belichtung
  dazwischen) -> linear Rec. 2020 = `OutputScene`; `OutputPicture` mit
  Tonkurve, Gamut-Kompression und Kurve des Zielraums (`cms`-Shaper, nur
  Matrixprofile), `OutputCamera` wie R2. `Options.Profile/Exposure/Space`,
  `File.RGBA/RGBA64`, `DevelopLinear` heisst jetzt `DevelopPlanes`,
  `ProcessVersion` 1. Kosten: 30 ms bei 6 MP, 55 ms bei 24 MP (M5).
- Tonkurve: log-logistisch x^c/(x^c+k^c), skaliert auf 1 bei W, an die
  Kamera-JPEGs angepasst (Szenen-Y gegen JPEG-Y, Median je Viertelblende,
  fuenf Bilder): c = 1,52, k = 0,22, W = 3, auf +-3 Stufen (8 Bit) genau.
  Mittelgrau 3,7 Blenden unter dem Kamera-Weiss, Kamera-Weiss bei 245.
  Angewendet je Kanal in Rec. 2020: gegen die JPEGs (8x8-Mittel, Delta E 76
  Median) Tageslicht 2,2/1,5/5,4/3,4 statt 2,3/1,7/5,4/3,4 farbtonerhaltend
  in ProPhoto, Kunstlicht 3,7 statt 6,4: die Kameras ziehen helles Orange zu
  Gelb, farbtonerhaltend wurde die Lampenwand pfirsichfarben. Die Tonkurve
  eines DCP wirkt farbtonerhaltend in ProPhoto wie bei Adobe.
- Gamut: Abstand zur Achromaten (a-c)/a ab 0,9 per Potenzkurve (p = 3)
  gestaucht, 1,3 erreicht den Rand; der Rand behaelt 98 % Saettigung. Vor
  der Kurve in Rec. 2020, nach der Matrix im Zielraum, dazu Skalierung > 1.
- Lichter: geclippte Photosites nur aus nicht geclippten Nachbarn
  geschaetzt, mit paarweisen Verhaeltnissen (geometrisches Mittel am Rand);
  aendert die Messwerte nicht messbar.
- Pruefung: Crops gegen gemessene Lab-Werte der Kamera-JPEGs (3x3 Felder):
  Tageslicht Delta E 3,0 im Mittel, Lampe 3,6 (vorher 15 bis 17 an der
  Wand). Unit-Tests fuer Weissraeume, McCamy, ein und zwei Matrizen
  (Rundlauf Neutral <-> Weiss 2500 bis 7500 K), ForwardMatrix gegen
  ColorMatrix, AB/CC, DCP-Parser, HSV-Tabellen, Kurven, Gamut, Grau bleibt
  grau in jedem Raum, Profil eines Nutzers wirkt. Fuzz: 30 Mio. Laeufe
  Parser, 14 Mio. Datei mit Entwicklung, ohne Befund. Galerie mit
  `example-photos -develop` im echten Fenster geprueft.
- Galerie: `raw.Decoder{Develop, Space}` entwickelt (halbe Groesse fuer
  Thumbnails, ScaledDecoder), faellt ohne Rohdaten oder Matrix auf die
  Vorschau zurueck. Neues `asset.Versioned`: die Version des Decoders geht
  in den Cache-Schluessel (`Key.Decoder`), leer bleibt jeder Schluessel wie
  er war.
- Offen fuer R4: Schwarzweiss-Stil wird farbig entwickelt; Sonys JPEG bei
  Kunstlicht waermer und satter (Portrait 3 bis 12 % satter als wir); DRO
  Auto hebt in den JPEGs die Schatten. Eine echte DNG fehlt weiter.

Stand R4, Teil A: kameratreu durch Abgleich mit der Vorschau (22.11.2026):

- SR2 untersucht: 0x7800 ist je Stil eine Matrix mit Zeilensumme 1056
  (Schwarzweiss: Einheitsmatrix), 0x7801 die Mischung 19:38:7, 0x7805/0x7806
  eine Basiskurve des Stils (96 Punkte, Eingang bis 2^21 = Clip, Ausgang
  bis 2^18, kodiert): Portrait, Landscape und Schwarzweiss je eigene, alle
  Portrait-Dateien dieselbe. Gegen die JPEGs passt die Kurve nur mit einem
  Versatz, der von -1 EV in den Schatten bis -1,9 EV am Weiss wandert: DRO
  Auto wirkt darueber hinaus, die Basismatrix der Kamera steht nicht im
  Block. Darum nicht nachgebaut, sondern gemessen.
- `LookCamera` (Standard): je Datei gegen die groesste Vorschau gemessen,
  wenn sie den Ausschnitt zeigt (Seitenverhaeltnis auf 1 %, mindestens 256
  Pixel breit; das 160x120-Thumbnail mit Balken faellt heraus). Zellen von
  4x4 Vorschaupixeln (A7 III: 404x270), Mittel der Photosites ohne
  geclippte, linear in Rec. 2020 mit dem Weissabgleich der Aufnahme; die
  Vorschau ueber die Kurven von `cms` linear in ihrem Raum. Modell: Matrix
  (Szene -> Vorschauraum vor der Kurve), eine Kurve fuer alle Kanaele, je
  Kanal; drei Runden: Kurve als Median je Achtelblende, monoton per PAV,
  oben in 1,5 EV auf 1; Matrix per kleinster Quadrate des relativen
  Fehlers, die schlechtesten 10 % verworfen. Ein Viertel der Zellen passt,
  ein Viertel prueft: nur wenn der Rest unter dem neutralen Look und unter
  Delta E 10 liegt, gilt der Look. Graue Vorschau (99 % der Zellen unter 3 %
  Kanalabstand): Matrixzeilen gleich, Ausgabe exakt grau. 73 ms je Datei,
  einmal (`sync.Once` am File); der Entwickler wird mitbenutzt, seine Pegel
  auf den Weissabgleich der Aufnahme umgerechnet.
- Ergebnis gegen die vollen Kamera-JPEGs (8x8-Bloecke, Delta E 76 Median,
  neutral -> kamera): Schwarzweiss 10,5 -> 0,4; Portrait 2,2 -> 1,2 und
  1,5 -> 1,2; See 3,4 -> 0,9; Kunstlicht 3,7 -> 1,8; Landscape ISO 16000
  5,4 -> 2,9 (die Schatten bleiben heller, DRO wirkt dort lokal).
- `Options.Look`, `Decoder.Look` (in `DecoderVersion`), `ProcessVersion` 2.
  Ein Profil in `Options.Profile` entwickelt neutral bzw. mit seiner Kurve.
- Tests: synthetische Kamera (Matrix, Kurve, Schwarzweiss vor der Kurve
  gemischt) wird aus ihrer Vorschau zurueckgemessen, Delta E 1,1 bzw. 0,16
  an anderen Farben durch die ganze Pipe; die Vorschau einer anderen Szene
  wird abgelehnt; PAV.
- Offen (Teil B): Kontrast, Saettigung, Schaerfe und DRO als eigene
  Stufen, die man gegen die Wahl der Kamera verstellen kann; dafuer fehlen
  Aufnahmen mit Creative Style Standard und Neutral, Kontrast +-3, DRO aus
  und Lv5. DRO lokal nachbilden. Eine echte DNG fehlt weiter.

## 52. Android und iOS: mobiles Backend, Systemtastatur, Safe Area, Zurueck

Anlass (26.11.2026): Eine gift-Anwendung soll ohne nennenswerten
Zusatzcode auch auf Android und iOS laufen. Ein Demo (Kotlin-Activity,
Swift-ViewController, Go-Paket fuer `ebitenmobile bind`) belegt das im
Android-Emulator und im iOS-Simulator auf iPhone und iPad. Der Desktop
verhaelt sich dabei unveraendert; jede Aenderung unten ist auf dem Desktop
entweder nicht vorhanden (Build-Tags, `mobilePlatform`) oder eine Null, die
nichts aendert. Die eine Ausnahme ist gelinkter Code: `backend/ebiten`
importiert Ebitengines `exp/textinput` auf jeder Plattform. Dessen `init`
registriert auf macOS eine Objective-C-Klasse
(`EbitengineTextInputClient`) und ueberall passive Haken fuer Ebitengines
VM-Gast; eine Eingabesitzung oeffnet auf dem Desktop nie etwas, weil die
Bruecke nur bei `mobilePlatform` entsteht.

Nachtrag (27.11.2026): Das Systemzurueck von Android (Taste und
Randgeste) folgt jetzt der Navigation der Anwendung und verlaesst sie
erst auf der ersten Ansicht; siehe "Zurueck (Android)". Escape, der
Desktop und iOS bleiben unveraendert.

### Das Spiel: `NewGame`

Auf Android und iOS besitzt das Betriebssystem Prozess und Frame-Schleife;
`Run` kann kein Fenster oeffnen und liefert dort einen Fehler.
`backend/ebiten.NewGame(newApp func() *gift.App, Config)` gibt das Spiel und
seine Optionen fuer Ebitengines Paket `mobile` zurueck. Es nimmt einen
Konstruktor und keine App, wegen Abschnitt 5 und 6: die Goroutine, die eine
App erzeugt, ist ihr UI-Executor, und die Frame-Schleife muss auf ihr
laufen. `init` laeuft auf einer anderen Goroutine als Ebitengines Schleife,
also erzeugt das Spiel die App bei seinem ersten Aufruf aus der Schleife.
`Run` und `NewGame` teilen sich `newSession`, sodass Frame-Modell,
Eingabebruecke und Renderer dieselben sind.

`mobilePlatform` ist eine Konstante (`android || ios`). Sie schaltet ab, was
ein Telefon nicht hat (Touchpanel unter `/dev/input`, Display-Durchgang) und
setzt die mobilen Voreinstellungen: `NoMouse` ist dort immer an, weil
Ebitengine v2.10.5 auf Android und iOS keine Maus liest und der Cursor
sonst bei (0, 0) schweben wuerde; die Systemtastatur ist an, solange
`Config.NoNativeKeyboard` sie nicht abschaltet. Eine leere `Config` ist
damit die ganze mobile Einrichtung.

### Safe Area

Die Safe Area ist Fensterzustand wie Viewport und Dichte: das Backend setzt
sie mit `App.SetSafeArea` auf der UI-Goroutine, in logischen Pixeln, auf
ganze Pixel aufgerundet. Eine Aenderung baut alles neu, weil Views sie im
Build lesen (`BuildContext.SafeArea`, `Context.SafeArea`,
`LayoutContext.SafeArea`, `App.SafeRect`); sie aendert sich bei einer
Drehung, also selten. Sie ist nicht `Element.Obstructs`, das der Tastatur
gehoert und mit dem Fokus kommt und geht.

Den Inhalt rueckt genau eine Stelle ein: `ui.Window`, wenn es den ganzen
Viewport bekommt, legt seinen Inhalt in das sichere Rechteck
(`IgnoresSafeArea` schaltet das ab). Ein verschachteltes Fenster wendet
nichts an, sodass nichts doppelt eingerueckt wird. Zwei weitere Stellen
lesen sie im Layout, ohne etwas einzuruecken: das Sheet legt seine
abgerundete Flaeche bis an den Fensterrand aus (`sheetReach`), weil ein
abgerundeter Hintergrund nicht ueberlaufen kann, und die oberste Ebene
platziert Toast, Popover und Menue ueber `safeWindow` im sicheren
Rechteck. Balken (TabBar, NavigationStack), Scrim und die gezeichnete
Tastatur malen hinter die Systemleisten (`BleedSafeArea`, `ui.Edges`). Das
Ueberlaufen der Balken ist nur Malen: `PaintContext.SafeAreaBleed` und
`Element.ClipBleedsSafeArea` vergroessern Hintergrund und Malclip bis an
den Fensterrand, die Trefferflaeche und das Layout bleiben, wo sie sind.
`BleedSafeArea` gibt es nur an den Containern (Stack, Box, Overlay), weil
ein Balken ein Container ist.

Die Plattform kennt die Leisten auf ihrem eigenen Thread und oft bevor die
App existiert. `backend/ebiten.SetSafeArea(geom.Insets)` nimmt sie deshalb
von jedem Thread an, in Ebitengines aeusseren Einheiten (dp, Punkte), als
prozessweiten Briefkasten; das Spiel rechnet sie vor dem naechsten Update
mit dem Faktor um, den nur es kennt, und reicht sie an die App.
Der Host ruft sie nicht direkt: `backend/ebiten` ist kein Paket, das eine
Anwendung bindet, und gobind traegt eine Struktur wie `geom.Insets` nicht
als Wert. Also leitet das gebundene Paket der Anwendung die Funktion mit
einer Zeile weiter, die die vier Kanten einzeln nimmt.
`Config.SafeArea` ist eine feste Safe Area fuer Desktop und Kiosk (Rahmen,
Overscan). `gifttest.Options.SafeArea` und `Harness.SetSafeArea` testen
sie.

### Systemtastatur

Die Naht ist `TextInputClient` (der Interaktor beschreibt den Text um die
Auswahl: `Before`, `After`, `Selected`, `Caret`, `Secure`), `App.TextInput`
(dasselbe fuer den fokussierten Knoten, Caret im Raum von `Event.Pos`) und
`App.ReplaceText` mit `EventTextReplace` ("ersetze die Auswahl und diese
Bytes um sie herum durch diesen Text"), gezaehlt in
`Diagnostics.TextReplacements`. Das ist die eine Bearbeitung, die eine
Eingabemethode braucht und ein Tastendruck nicht ausdruecken kann. Die
Nutzlast folgt der Regel von Abschnitt 49: `Event` bleibt ohne Zeiger, der
Text und die beiden Zaehler kommen ueber `EventContext.TextReplacement`,
wie die Ablage ueber `EventContext.Drop`. Ein Client darf von langem Text
nur ein Fenster um die Auswahl melden; `len(Before)` ist dann kein Offset
im Dokument, und ein Backend vergleicht Zustaende als Text. `ui` meldet je
Seite hoechstens 4 KiB. Kein Preedit (Abschnitt 14): die
Komposition steht als Text im Feld. Die Return-Taste ist eine Taste
(`KeyEnter`), kein Zeilenumbruch im Text. `ui.TextField`, `SecureField`,
`SearchField`, `TextArea` und `CodeEditor` implementieren die Naht;
`TextEditor.ReplaceAround` rechnet.

`App.SetPlatformKeyboardAvailable` sagt, dass die Plattform eine Tastatur
hat (das Backend setzt es einmal beim Einrichten), und ein Feld fragt dann
ohne den Kioskschalter von Abschnitt 19 nach einer Tastatur. Ohne diese
Meldung haette jedes Backend mit Systemtastatur von einem Schalter in `ui`
abgehangen, den es nicht importieren darf (Abschnitt 3).
`App.SetPlatformKeyboardActive` sagt, dass die Systemtastatur gerade bedient;
die gezeichnete tritt dann zur Seite. Das Backend meldet das nach der
Eingabe des Ticks und vor dem Build, damit ein Feld, das ein Tipp gerade
fokussiert hat, die gezeichnete nicht einen Frame lang bekommt (deren
Reveal-Scroll bliebe sonst stehen); ein Fokus, der erst in `App.Update`
wandert, haengt einen Frame nach. Den Caret frei zu halten ist dann
Sache des Backends oder der Plattform darunter (Ebitengine verschiebt
unter Android und iOS das Bild anhand von `TextInputState.Caret`; deshalb
`adjustNothing` unter Android, das Fenster aendert seine Groesse nicht).

Kompromiss, ausdruecklich vom Auftraggeber entschieden: Passwortfelder
bekommen die Systemtastatur im normalen Modus. Ebitengine kann keinen
Passwortmodus anfordern, die Tastatur darf also lernen und vorschlagen, was
in sie getippt wird. `TextInputState.Secure` wird gemeldet, damit ein
Backend den Modus anfordert, sobald es das kann; `Config.NoNativeKeyboard`
mit dem Kioskschalter gibt jedem Feld die gezeichnete Tastatur.

### Zurueck (Android)

Android hat ein Systemzurueck: die Zuruecktaste und die Wischgeste vom
Rand. Der Nutzer erwartet davon, was die Zurueck-Affordanz der Anwendung
tut (einen Bildschirm vom Stack nehmen, ein Sheet, einen Dialog, ein Menue
schliessen), und dass die Anwendung erst auf ihrer ersten Ansicht
verlassen wird. Bis hierhin gab der Host Zurueck an Android zurueck, das
die Task in den Hintergrund schob, egal wie tief man navigiert war.

Warum nicht Escape: Escape ist eine Taste, und ein Knoten, der sie
verbraucht, sagt nichts darueber, ob etwas geschehen ist.
`ui.NavigationStack` verbraucht Escape auf seinem Wurzelbildschirm mit
Absicht, damit die Taste nicht weiterwandert und etwas schliesst, das man
nicht sieht. Zurueck hat einen Dritten, den Escape nicht hat: das
Betriebssystem, das die Anwendung verlaesst, wenn gift nicht zurueckgeht.
Ein Knoten, der Zurueck nicht ausfuehren kann, muss es deshalb ablehnen,
nicht verbrauchen. Das Verhalten von Escape bleibt, wie es ist; die beiden
Wege sind getrennt, und ein Test treibt Zurueck mit `Harness.Back`, nicht
mit `Harness.Key`.

Predictive Back verlangt die Antwort vorher. Android zeigt waehrend der
Geste, also bevor der Finger losgelassen ist, entweder die Seite
darunter oder den Startbildschirm, und eine Anwendung, die sich
angemeldet hat (ab `targetSdk` 36 der Standard), bekommt weder
`onBackPressed` noch die Zuruecktaste, sondern nur noch den Callback,
den sie vorher aktiviert hat. Zurueck ist deshalb zuerst eine Frage und
dann eine Handlung: `gift.BackHandler` hat `CanGoBack() bool` und
`GoBack(*EventContext)`. Ein Knoten antwortet entweder ueber seinen
Interaktor, wenn der die Schnittstelle erfuellt (beim Anwenden des
Elements erkannt und am Knoten gemerkt, gezaehlt wie
`Element.KeyFallback`), oder ueber das Feld `Element.Back`, das keinen
Interaktor braucht: der Knoten ist dann kein Trefferziel und kein Halt
fuer blubbernde Ereignisse. Das brauchen `ui.OnBack` und `Modal`, denn
eine Huelle, die nur "Zurueck geht hierhin" bedeutet, darf keinen Tipp
nehmen, der dem Geschwister darunter gehoert. Sind beide gesetzt, wird
`Element.Back` gefragt. `CanGoBack` ist ein reines Lesen des Build- und
Knotenzustands, ohne Seiteneffekt und ohne Allokation, weil das Backend
es auf Android nach jedem Update fragt. Wahr heisst "ich nehme es", auch
als bewusste Sperre, die nichts tut: ein Modal ohne `OnDismiss` ist wie
ein Android-Dialog, der nicht abbrechbar ist, damit Zurueck eine
Anwendung nie hinter einem Dialog verlaesst, der eine Antwort verlangt.
`GoBack` laeuft nur direkt nach einem wahren `CanGoBack`, in der
Eingabephase.

Der Weg (`App.Back`, und dieselbe Frage ohne Handlung `App.CanGoBack`):
(1) solange das fokussierte Feld eine Tastatur angefordert hat, gifts
gezeichnete oder die des Systems, nimmt Zurueck ihm den Fokus und tut
sonst nichts; `CanGoBack` ist so lange wahr (auf Android nimmt die
Eingabemethode Zurueck vorher selbst, siehe unten). (2) Kandidat L ist der
letzte Knoten in Dokumentreihenfolge innerhalb der aktiven Fokusfalle,
dessen `BackHandler` jetzt `CanGoBack` bejaht, ohne verdeckte,
deaktivierte und abgehende Overlays. Ablehnende werden uebersprungen, so
verdeckt ein spaeterer Handler, der ablehnt, keinen frueheren mehr: ein
innerer Stack auf seiner Wurzel laesst den aeusseren poppen. (3) Der
fokussierte Knoten und seine Vorfahren werden von innen nach aussen
gefragt; der erste, der bejaht (C), geht zurueck, ausser L liegt in C,
dann L. Ein Fokus in einem verdeckten Teilbaum, in einem abgehenden
Overlay oder ausserhalb der aktiven Fokusfalle zaehlt nicht. (4) Sonst L.
Die Dokumentreihenfolge ist die Regel von `KeyFallback`: ein
verschachtelter Stack gewinnt gegen den aeusseren, ein Sheet oder Modal
ueber dem Inhalt steht spaeter im Baum. Der Fokus entscheidet zwischen
Nachbarn (zwei Stacks nebeneinander: der, in dem gearbeitet wird), aber
nicht gegen einen tieferen: ein gerade getippter Tab ist fokussiert und
liegt nicht im Stack seines Tabs, Zurueck poppt trotzdem diesen Stack. Ein
Stack auf seiner Wurzel lehnt ab, sodass Zurueck ein Sheet um ihn
schliesst; mit Escape geht das nicht. Ein Backend ruft `App.Back`
hoechstens einmal pro Eingabephase, weil die Handler aus dem Build
antworten. Gezaehlt wird in `Diagnostics.BackRequests`.

Die Rastung fuer die Geste: Androids Zurueck-Geste beginnt mit einer
Beruehrung am Rand, die die Anwendung bekommt, bevor das System sie
abbricht. Fuer gift ist das ein gewoehnlicher Druck, und ein Druck
ausserhalb eines Menues oder Popovers schliesst es. Ohne Rastung fand
das folgende Zurueck dann nichts mehr und verliess die Anwendung, oder
es poppte den Bildschirm unter dem Menue (auf dem Emulator gefunden).
Darum merkt sich ein Touch-`PointerDown` innerhalb der Randzone links
oder rechts das Zurueck-Ziel dieses Moments, wenn es eins gibt; ist eine
Tastatur angefordert, rastet die Tastatur selbst, denn der Druck neben
das Feld nimmt sie schon weg, und das folgende Zurueck ist dann an sie
verbraucht, statt auch noch zu poppen; nimmt die Systemtastatur die
Geste selbst und geht zu (`App.DismissSoftKeyboard` vom Backend), faellt
diese Rastung mit ihr, denn es folgt kein Zurueck. `CanGoBack` bleibt
gerastet wahr. Ist beim naechsten `Back()` das Ziel ein anderes als das
gemerkte und kann das gemerkte nicht mehr zurueck (das Menue ist zu,
oder eine Fokusfalle, die der Druck aufgestellt hat, schliesst es aus),
wird Zurueck verbraucht und tut nichts. Hat die Beruehrung nur den Fokus
verschoben, wie es ein Druck auf etwas nicht Fokussierbares tut, geht
das gemerkte Ziel zurueck; sonst wirkt es normal. Die Rastung
ueberdauert nur eine Beruehrung, die die Plattform abbricht
(`App.PointerCancel`, so meldet jedes Backend "die Plattform hat die
Geste uebernommen"). Das Loslassen der rastenden Beruehrung loest sie
immer: das war ein Tipp am Rand und keine Geste, etwa auf die
Zurueck-Taste der Leiste, die dort sitzt, oder ausserhalb eines Menues,
das er geschlossen hat. Sonst haette ein Tipp auf diese Taste, der zur
Wurzel poppt, oder ein Tipp, der ein Menue auf der Wurzel schliesst, das
naechste Zurueck verschluckt, statt die Anwendung zu verlassen. Jeder
andere Druck (nicht am Rand, oder Maus) loest sie ebenso, und jede neue
Beruehrung am Rand rastet neu gegen den Baum, den sie vorfindet; nur ein
weiterer Finger, am Rand oder nicht, solange der rastende noch liegt,
gehoert zur selben Geste. Ein weiterer Finger, den gift ablehnt
(`Diagnostics.DiscardedTouches`), rastet weder noch loest er, denn sein
Loslassen erreicht keinen Zeiger, der die Rastung loesen koennte. Bricht
der Nutzer die Geste ab, meldet das Backend `App.BackCancel` (Android:
`handleOnBackCancelled`), und die Rastung faellt, damit `CanGoBack` auf
der ersten Ansicht nicht wahr bleibt und die naechste Geste nicht ins
Leere geht.

Die Randzone ist eine Plattformtatsache wie die Systemtastatur: der Kern
haelt den Mechanismus, ausgeschaltet (Breite 0), und das Backend meldet
die Breite mit `App.SetBackGestureEdge`. backend/ebiten tut das nur fuer
`GOOS=android`, mit 40 logischen Pixeln (Androids Zone ist 24 dp bei der
Standardempfindlichkeit, breiter bei der hoechsten). Auf dem Desktop, auf
iOS, in gifttest und in auto rastet nichts; ein Test des
Android-Verhaltens setzt `h.App().SetBackGestureEdge(40)` selbst.

Was die Views tun: NavigationStack ruft `onBack` oberhalb der Wurzel;
Sheet, Modal, Alert und Popover rufen `OnDismiss` oder sperren; Menue und
Kontextmenue schliessen; `imageviewer.Fullscreen` schliesst erst die
Karte, dann den Betrachter; mit `Closable(false)` ist nur das Schliessen
des Betrachters gesperrt, und waehrend er schliesst, tut Zurueck nichts;
der Dateiwaehler geht ein Verzeichnis hoch, dann `onCancel`, sonst lehnt
er ab. `ui.OnBack(content, action)` ist der Haken fuer eigene Navigation
(Assistent, Pager), `.Disabled(b)` sagt, dass es nichts zum Zurueckgehen
gibt; das steht im Build, aus demselben Grund wie `CanGoBack`.

Das Backend nimmt Zurueck wie die Safe Area als prozessweiten Briefkasten:
`backend/ebiten.Back()` zaehlt atomar eine Anfrage und weckt das Spiel,
von jedem Thread, auch bevor das Spiel existiert, und blockiert nie. Das
Spiel fuehrt eine Anfrage pro Tick in der Eingabephase aus und haelt sich
wach, solange weitere warten. Eine pro Tick, weil die Handler
Build-Zustand lesen: zwei schnelle Zurueck nehmen zwei Bildschirme vom
Stack, der zweite nach dem Build des ersten, und nicht zweimal denselben.
Nach jedem Update fragt das Spiel `App.CanGoBack` (auf Android oder wenn
ein Zuhoerer registriert ist), legt die Antwort in ein `atomic.Bool`
(`backend.CanGoBack`) und ruft bei einer Aenderung den Zuhoerer von
`backend.SetBackListener` auf seiner Goroutine; ein neuer Zuhoerer hoert
den aktuellen Wert einmal. Ein unveraenderter Tick alloziert nichts.
gobind traegt keine Funktionswerte, also ist der Zuhoerer eine
Schnittstelle `BackListener`, die das gebundene Paket mit derselben
Methode deklariert und weiterreicht, wie bei `SetSafeArea`;
`SetBackListener(nil)` entfernt ihn. `backend.CancelTouches` und
`backend.CancelBack` sind Merker, die der naechste Tick abholt: der
erste beendet die liegenden Beruehrungen mit `App.PointerCancel` statt
mit einem Loslassen und ignoriert sie, bis Ebitengine sie nicht mehr
fuehrt, der zweite erreicht `App.BackCancel`. Mit `Config.NoInput`
werden Anfragen und Meldungen verworfen und die Antwort ist falsch. Die
Antwort kann einen Frame alt sein: kommt Zurueck genau in dem Moment, in
dem gift nicht mehr kann, lehnt gift ab und der Druck tut nichts; der
naechste geht an Android.

Der Host (Kotlin, `ComponentActivity`, androidx.activity ab 1.8) meldet
sich im Manifest mit `android:enableOnBackInvokedCallback="true"` an und
registriert zwei `OnBackPressedCallback`s. Der zuletzt hinzugefuegte
wird zuerst gefragt; er ist genau dann aktiv, wenn gift zurueckgehen
kann, ruft `Mobile.back()` und bei abgebrochener Geste
`Mobile.cancelBack()`. Der Zuhoerer postet auf den Hauptthread und liest
dort `Mobile.canGoBack()` neu, statt den uebergebenen Wert zu nehmen,
damit sich zwei Posts nicht vertauschen. Darunter liegt "verlassen",
immer aktiv, mit `moveTaskToBack(true)`, nie `finish()`, weil Ebitengine
seine Ansicht im selben Prozess nicht neu aufsetzen kann. Immer aktiv,
weil die erste Fassung (aktiv nur unter API 31 oder ohne Task-Wurzel) im
E2E-Test scheiterte: auf dem Android-16-Emulator (API 36, `targetSdk` 35
und 36, `enableOnBackInvokedCallback`) beendete das System die
Wurzel-Activity, wenn kein Callback aktiv war, statt die Task in den
Hintergrund zu schieben, wie es die Aenderung in API 31 nahelegt. Der
naechste Start legte eine zweite Ebitengine-Ansicht im selben Prozess an
("atlas: requestToRestoreGPUResources was called unexpectedly"), und der
Prozess endete. Der Preis: keine vorausschauende Animation zum
Startbildschirm.

Die `EbitenView`-Unterklasse gibt `KEYCODE_BACK` in `onKeyDown` und
`onKeyUp` mit false zurueck, damit der alte Tastenweg (unter API 33,
oder unter `targetSdk` 36 ohne Anmeldung) ueber `Activity.onBackPressed`
beim `OnBackPressedDispatcher` ankommt; `EbitenView` verbraucht sonst
jede Taste. Sie behandelt ausserdem `MotionEvent.ACTION_CANCEL`, die
zweite Korrektur aus dem E2E-Test: Ebitengine v2.10.5 ignoriert es, die
Geste bricht aber die Randberuehrung der Anwendung ab, die dann
gedrueckt bliebe, sodass der naechste Tipp verschluckt wurde. Die
Unterklasse ruft zuerst `Mobile.cancelTouches()`, damit gift einen
Abbruch hoert und kein Loslassen, das an der letzten Position eine Taste
ausloesen wuerde, und laesst dann jeden Zeiger in Ebitengine los
(`Ebitenmobileview.updateTouchesOnAndroid` mit `ACTION_UP`; die Position
ist gleich).

Zurueck bei offener Systemtastatur erreicht die Activity nicht: die
Eingabemethode verbraucht es selbst und geht zu, Ebitengine meldet das
Ende der Texteingabe, und gift nimmt dem Feld den Fokus. iOS hat kein
Systemzurueck; dort ist nichts zu tun.

E2E auf dem Emulator (API 36): Zuruecktaste und Geste geprueft fuer
NavigationStack, Sheet, Alert, Menue und Systemtastatur; Verlassen ueber
`moveTaskToBack` behaelt Zustand und PID. Gefunden und behoben: die zwei
Host-Korrekturen oben (`leave` immer aktiv, `ACTION_CANCEL`) und die
Rastung fuer die Geste. Mit `CancelTouches` und `CancelBack` erneut
geprueft: eine Geste, die auf der Zurueck-Taste der Leiste beginnt, poppt
genau einmal; ein Tipp am Rand, der ein Menue auf der ersten Ansicht
schliesst, schaltet den Callback ab; eine abgebrochene Geste meldet
`CancelBack` und schaltet ihn ebenso ab; die Geste bei offenem Menue
schliesst nur das Menue.

### Plattformpakete

`clipboard`, `notify`, `kiosk/system` und `typst/embedded` haben auf iOS
ihren nicht unterstuetzten Weg (`darwin && !ios`), wie schon auf Android.
Der Arbeitsfarbraum ist auf iOS sRGB, weil Ebitengine die Metal-Ebene dort
nicht kennzeichnet (Abschnitt 51).

### Pruefkommandos

Zusaetzlich zu `go vet ./... && go test ./...`, mit NDK bzw. Xcode:

```text
GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC=<NDK>/aarch64-linux-android24-clang \
  go vet ./backend/ebiten ./ui/... .
GOOS=ios GOARCH=arm64 CGO_ENABLED=1 \
  CC="$(xcrun --sdk iphonesimulator --find clang) -isysroot $(xcrun --sdk iphonesimulator --show-sdk-path) -target arm64-apple-ios17.0-simulator" \
  go build ./... && go vet ./backend/ebiten ./ui/... .
go test -race ./ui ./backend/ebiten .
```

Beim Nutzer: Android-Geraet und iPhone, nicht nur Emulator und Simulator.

Offen: `DateField` und `TimeField` als `TextInputClient` mit Ziffernmodus,
sobald Ebitengine Eingabetypen kennt; eine rendererneutrale Meldung des
Rechtecks der Systemtastatur an die vorhandene Freistellung; Zurueck auf
echten Geraeten pruefen, unter API 33 (Tastenweg); Ebitengine sollte
`ACTION_CANCEL` selbst behandeln (upstream melden), dann entfaellt die
Korrektur im Host; schnelle Tipps (unter etwa 100 ms) wurden auf dem
Emulator nicht zuverlaessig erkannt (TPS im Leerlauf?), gesondert
untersuchen; der Fortschritt der Geste (`handleOnBackProgressed`) wird
nicht an gift gereicht, ein Stack zeigt die Seite darunter also nicht
schon waehrend der Geste.

## 53. Kiosk-Installer: Installation und Updates aus dem Repository

Anlass (05.12.2026): Fremde gift-Programme sollen sich auf einem frischen
Raspberry Pi OS mit einer Zeile als Kiosk einrichten lassen und danach bei
jedem Start aus ihrem Git-Repository aktualisieren, ohne eigene
Installationsskripte (Vorbild: `scripts/install.sh`, `update.sh` und
`provision.sh` von eventprint):

    sudo go run github.com/worldiety/gift/cmd/kiosk-installer@latest github.com/owner/app/cmd/app install

### Entscheidungen

- Die Anzeige ist die vorhandene Kiosk-Sitzung aus `kiosk/system`
  (Abschnitt 42): `<name>-kiosk.service` mit labwc als root auf tty1 im
  Platz des Display-Managers. Damit finden die Einstellungen des
  Kiosk-Pakets die Installation, Drehung und Startwahl wirken weiter.
- Das Hintergrundbild zeichnet swaybg aus dem Autostart von labwc. Es steht
  ab dem Start der Sitzung, waehrend des Updates und bei jedem Neustart des
  Programms. `Installation.Backgrounds` kopiert die Bilder nach
  `/etc/<name>/backgrounds`; jeder Bildschirm bekommt das Bild mit der
  naechsten Form, davon das kleinste, das ihn fuellt (sonst das groesste).
  Die Groesse kommt aus dem bevorzugten Modus in `/sys/class/drm`, gedreht
  wie `kiosk.conf` sagt; `SetRotation` waehlt neu.
- `Installation.Launcher`: Die Sitzung startet statt des Programms
  `gift-kiosk-installer launch <programm>`. Der Launcher ruft
  `systemctl start gift-kiosk-installer.service` auf, das wartet auf den
  Oneshot dieses Starts oder kehrt sofort zurueck, und wird dann per exec
  zum Programm, mit `args` und `env` aus `install.yml`. Der Update-Dienst
  ist bewusst nicht vor der Kiosk-Unit eingeordnet, sonst bliebe der
  Bildschirm waehrend des Baus dunkel.
- `StartLimitIntervalSec=0` an der Kiosk-Unit: Ein Kiosk gibt nie auf.
- Programm und Installer laufen als root ohne Sandbox, wie der Kiosk.
- Ein fehlgeschlagenes Update (Netz, Bau, Pakete, post_script) laesst das
  installierte Programm stehen und endet mit Erfolg; der naechste Start
  versucht es erneut, weil die Revision erst nach Erfolg gespeichert wird.
- `post_script` laeuft nach jedem Bau einer neuen Revision, nicht nur bei
  Aenderung von `install.yml`: Ein Skript kopiert oft Dateien des
  Repositorys, deren Aenderung `install.yml` nicht beruehrt. Es muss
  wiederholbar sein. Wie in GitLab CI laeuft die Liste in einer Shell, jeder
  Befehl wird vorher ausgegeben, der erste Fehler bricht ab.
- Pakete nach Paketverwaltung (`packages: {apt: [...]}`), eine schlichte
  Liste ist apt. Umgesetzt ist nur apt (Debian, Raspberry Pi OS, Ubuntu).
- YAML liest `go.yaml.in/yaml/v3` (MIT/Apache), mit `KnownFields`, damit
  Tippfehler auffallen. Die einzige neue Abhaengigkeit des Moduls.
- Das Repository ergibt sich aus dem Paketpfad wie beim go-Kommando:
  github.com fest, sonst das `go-import`-Tag von `?go-get=1`.
- Gebaut wird mit `golang-go` der Distribution (`/usr/bin/go`, ein
  Basispaket); `GOTOOLCHAIN=auto` holt die Version der `go.mod`. Die
  Umgebung ist die von root (`HOME=/root`), mit dessen ueblichen Caches,
  denselben wie bei `sudo go run`. Nie ein `go` aus PATH: Unter
  `sudo go run` stand dort zuerst die Toolchain im Modul-Cache.
- Ein Name, dessen `/etc/<name>` nicht vom Kiosk stammt, wird abgelehnt;
  `uninstall` loescht nur Dateien mit der Markierung des Kiosks.

### eventprint als erste fremde App (Nachtrag 05.12.2026)

Die Umstellung von eventprint brachte zwei Erweiterungen:

- `/etc/default/<name>`: Was nur ein Geraet betrifft (Drucker, Tokens,
  NAS-Kennwort), gehoert nicht ins Repository. Der Launcher liest die Datei
  bei jedem Start (`KEY=value`, Kommentare, `export`, Anfuehrungszeichen)
  und legt sie ueber das `env` der `install.yml`. Bestehende Boxen behalten
  ihre Datei.
- `session:` in `install.yml`: Befehle, die in der Kiosk-Sitzung neben dem
  Programm laufen, als root mit dessen Umgebung, etwa eventprints
  Anzeige-Schleife (Panel ins Querformat, Fernseher spiegeln). Der Launcher
  startet sie mit `Pdeathsig` vom selben Thread, der danach per exec zum
  Programm wird (`LockOSThread`); endet das Programm, beendet der Kernel
  sie, und ein Neustart der Sitzung laesst keinen zurueck.

### Drehung und Touch (Nachtrag 05.12.2026)

eventprint drehte das hochkant gebaute Panel mit eigenem Skript
(`wlr-randr --transform 270`), am Kiosk vorbei, und der Touch drehte nicht
mit: gift liest das Panel direkt aus `/dev/input` und bildete seine
Koordinaten ungedreht auf den Monitor ab.

- Die Drehung gehoert dem Kiosk (Einstellungen -> Anzeige, `kiosk.conf`,
  Autostart von labwc). `orientation: landscape|portrait` in `install.yml`
  (`Installation.Orientation`) dreht ein Panel der anderen Form bei der
  Installation, hochkant nach quer um 270 Grad, solange die Einstellungen
  nichts gewaehlt haben. Die Hintergrundbilder folgen der Drehung.
- `backend.SetTouchscreenRotation` dreht die Panel-Koordinaten wie wlroots
  einen Touchscreen auf einen gedrehten Ausgang legt (cursor.c,
  `apply_output_transform`). Der Kiosk ruft es beim Start, zwei Sekunden
  spaeter noch einmal (Autostart von labwc) und nach jeder Drehung in den
  Einstellungen. Auf dem Pi geprueft mit einem virtuellen Panel: Ein Zug
  quer ueber das hochkant gebaute Panel zieht das Control Center herunter.
- eventprint-displays dreht nicht mehr, es liest die Drehung fuer die
  Spiegelung und erkennt ihre Aenderung.
- Nachtrag: Nach einer Drehung zur Laufzeit (270 -> 0 in den Einstellungen)
  lag der Touch daneben. Nicht die Formel, sondern die Groesse: Ebitengine
  aktualisiert seine Monitore nur im Monitor-Callback von GLFW, und GLFW
  meldet Monitore nur beim Kommen und Gehen; `Monitor().Size()` blieb bei
  1920 x 1200. Im Vollbild bildet das Panel jetzt auf die Aussengroesse ab,
  die Ebitengine jedem `Layout` uebergibt. Auf dem Pi alle vier Drehungen
  nach Wechseln zur Laufzeit geprueft (virtuelles Panel, Tipps in
  Panel-Koordinaten auf die Knoepfe der Drehung).
- Kalibrieren durch Antippen nach jeder Drehung: nicht noetig, die Drehung
  ist eine reine Koordinatentransformation. Sinnvoll waere es einmal je
  Panel, fuer Touch-Controller, die gegenueber dem Bild verdreht,
  gespiegelt oder verschoben sind (billige HDMI-Panels mit USB-Touch), als
  Matrix vor der Drehung; nur wenn solche Panels vorkommen.

### Ein Weg (Konsolidierung)

Es gab drei Wege, ein gift-Programm als Kiosk auf ein Geraet zu bringen und
aktuell zu halten: "Install as Kiosk" in den Einstellungen (kopiert das
laufende Binary per pkexec), `Updates.App` mit `AppUpdater`/`Manifest`
(fertige Binaries von einem Webserver) und den Installer. Es bleibt der
Installer, fuer Installation und Updates:

- Entfernt: `AppUpdater`, `AppRelease`, `Manifest`, `Config.AppUpdater`,
  `Updates.App` und die Installation aus den Einstellungen samt
  `GIFT_KIOSK_ACTION=install`. Niemand nutzte sie, eventprint auch nicht.
- `system.Source` und `system.SourceFile`: Der Installer schreibt, woher er
  das Programm hat (Paket, Repository, Zweig, Revision, Zeitpunkt);
  `Startup.Source` liest es. Keine neue Methode an `System`; die
  Simulation taeuscht eine Quelle vor.
- Software Update zeigt "Dieses Programm" mit Quelle und Revision, sobald
  `Startup.Source` da ist, und "Neu starten und aktualisieren" ist der
  Neustart: Das Update laeuft ohnehin beim Start.
- Startup zeigt ohne Installation den Befehl, der genau dieses Programm
  installiert (`system.InstallCommand` mit dem Hauptpaket aus der
  Build-Info). Das Umschalten zwischen Kiosk und Desktop bleibt, auch per
  pkexec vom Desktop aus; das ist keine Installation.
- `System.Install` bleibt, der Installer ruft es auf.

### Leistung auf dem Raspberry Pi 5 (Nachtrag 05.12.2026)

Die Werkbank (`cmd/example-kiosk`) ruckelte auf einem Pi 5 mit 10-Zoll-Panel
(1200 x 1920, Dichte 1) mit rund 32 fps. Gemessen mit `-tags giftmetrics`,
`gift-touchinject` (Control Center ziehen) und `gpu_stats` des v3d-Treibers:

| Stand | Frame-Abstand p50 / p95 | GPU im Leerlauf | Glas pro Frame |
|---|---|---|---|
| vorher | 30,8 / 31,0 ms, auch ohne Eingabe | ~70 % | 4 live, 9 Durchgaenge, 5 Ziele |
| Timer-Korrektur | 16,5 / 30,0 ms | 0 % | unveraendert |
| plus Bild-Hintergrund | 16,5 / 20,3 ms, Mittel 17,4 | 3 % | 4 statisch, 0,01 Ziele |

- `App.after` meldete fuer die ganze Wartezeit eines Timers eine Animation
  an. Der Uhr-Ticker der Statusleiste wartet jede Minute auf die naechste
  Minute und hielt so den ganzen Bildschirm dauerhaft am Zeichnen. Jetzt
  wird nur die letzte Viertelsekunde angemeldet (`timerLead`), was bei
  jeder Leerlauf-Rate ab vier Ticks pro Sekunde rechtzeitig weckt.
- Glas ist nur ueber einem deckenden Bild statisch (backdrop.go). Der
  Standard-Hintergrund des Kiosks war ein Verlauf, also lasen alle vier
  Flaechen den Bildschirm jeden Frame zurueck. Er ist jetzt ein Verlauf als
  Textur (2 x 256 Pixel, gestreckt), ohne Bild-Pipeline.
- Touch: Die Touch Displays werden abgefragt (17 ms, real 20 bis 28 ms).
  kiosk/system installiert eine udev-Regel, die Touchscreens mit
  `poll`-Attribut auf 4 ms stellt.
- Verdecken (backend/ebiten/occlusion.go): Der Renderer beginnt einen Frame
  bei der letzten Op auf oberster Ebene, die den ganzen Frame deckend
  fuellt (Rechteck, deckender Verlauf, residentes deckendes Bild, ohne
  Drehung, Radius und Clip). Was davor liegt, wird nicht gezeichnet, nicht
  als Glas-Hintergrund geplant und nicht als Ebene vorbereitet, und zaehlt
  als `SkippedOccluded`. Der Fensterhintergrund unter dem Wallpaper faellt
  so immer weg, bei offener App Home-Screen, Glas und Dock.
- Statisches Glas (glassstatic.kage): Pixel, die eine Randbreite oder mehr
  innen liegen, mischen nur Toenung und Hintergrund; Brechung, Rand und
  Glanz sind dort null, das Ergebnis ist pixelgleich.
- GPU-Zeit pro Frame (`gpu_stats`, Render-Queue), vorher -> nachher:
  App minimieren 19,5 -> 14,3 ms (Frames im gleichen Lauf 187 -> 322),
  Control Center ziehen 17,4 -> 14,6 ms, Zurueckfedern in Settings 9,7 ms.
  Beim Minimieren bleiben Glas (4,4 ms) und Bilder (2,5 ms) die groessten
  Posten. Naechster Hebel: Hintergrund und statisches Glas einmal zu einer
  Textur zusammensetzen, solange sie sich nicht aendern (erledigt, siehe
  unten).
- Was bleibt: Das DSI-Panel haengt am Pi 5 an einem eigenen DRM-Geraet;
  labwc setzt jeden Frame per GPU fuer das Panel um (beim Ziehen 53 bis 70 %
  Last der Render-Queue).

### Der stillstehende Teil eines Frames (Nachtrag 05.12.2026)

- backend/ebiten/still.go: Der Renderer vergleicht die Liste mit der des
  Frames davor (ab dem Verdecker) und nimmt die von vorn gleichen Ops, in
  ganzen Einheiten der obersten Ebene, als stillstehenden Teil. Steht er
  zwei Frames gleich, beginnt er deckend und kostet mindestens zwei
  Frameflaechen, wird er einmal in eine Textur in Framegroesse gezeichnet;
  danach beginnt der Frame mit einem Quad. Er endet vor Video und vor dem
  ersten Glas, das den Bildschirm live liest.
- Die Textur ist nur ein Zeichen-Cache: Die Hintergruende des Glases plant
  der Renderer fuer den ganzen Frame wie ohne sie. Ein erster Entwurf nahm
  die Textur als Hintergrund des Glases dahinter; ein statisches Glas
  verwischt dann das ganze Bild statt nur das Wallpaper, am Rand eines
  Panes ein anderes Bild, und der Wechsel war zu sehen.
- Zwei Stufen: eine Textur wird benutzt, solange sie den Anfang des Frames
  zeigt, auch wenn mehr stillsteht. Ein laengerer Teil wird erst nach acht
  gleichen Frames gezeichnet, ueber die vorhandene Textur (ein Quad und nur
  die Ops dazu), und die kuerzere bleibt. Haelt der Finger das Control
  Center an, kommt es mit in die zweite Stufe; zieht er weiter, ist der
  Home-Screen allein sofort wieder da, ohne Frame ohne Textur.
- Flackern: glassstatic.kage las den Hintergrund ueber `dstPos`. Auf dem
  Framebuffer des OpenGL-Backends (DirectToScreen, der Kiosk auf dem Pi)
  laeuft `dstPos` von unten nach oben; jedes statische Glas zeigte sein
  Bild auf dem Kopf, in der Textur aber richtig, und jeder Wechsel
  flackerte. Der Shader nimmt jetzt die Position im Pane aus den
  Quellkoordinaten, wie glass.kage; die Uniform `BackOrigin` ist relativ zur
  Region. Bisher stand das Glas auf dem Pi also immer kopf, unter Metal nie.
- Geprueft per grim auf dem Pi: Home-Screen, Control Center halb gezogen und
  gehalten, Control Center offen, je mit und ohne stillstehenden Teil
  pixelgleich bis auf die Uhrzeiten.
- GPU pro Job (`gpu_stats`), ohne -> mit: App minimieren 8,6 -> 6,0 ms,
  Control Center ziehen 9,0 -> 5,1 ms (69 -> 45 % Last, p99 des
  Frame-Abstands 33,3 -> 17,7 ms), Control Center mit Pausen unter dem
  Finger 9,1 -> 4,8 ms (74 -> 45 %, p99 33,4 -> 17,6 ms, 7 Texturen in
  328 Frames). `RendererStats.Layers.StillHits` und `StillDraws`, im Report
  `still_hits` und `still_draws`; `Renderer.SetStillPart(false)` schaltet
  ihn fuer eine Messung ab.
- `gift-touchinject` kennt `move` (wie `swipe`, der Finger bleibt unten)
  und `up`, fuer Gesten mit Pausen.
- Cursor: Der Kiosk versteckt den Mauszeiger von labwc. kiosk/system legt
  unter `/etc/<name>/icons` ein Cursor-Thema ab, dessen Zeiger alle ein
  durchsichtiges Pixel sind (Xcursor, 68 Byte je Datei), und setzt
  `XCURSOR_PATH` und `XCURSOR_THEME` in der Umgebung der Sitzung. Vorher
  stand bis zur ersten Beruehrung ein Pfeil oben links und danach an der
  letzten Stelle.

### Offen

- Erledigt (05.12.2026): Der Installer aktualisiert sich selbst. Verlangt
  die `go.mod` des Programms ein neueres gift als den Installer
  (`go list -m`, Version aus der Build-Info), baut das Update erst den
  Installer dieser Version im Modul des Programms (`-mod=mod`, weil dessen
  go.sum nur das Programm kennt), legt ihn nach `/usr/local/sbin` und macht
  per exec mit ihm weiter; eine Umgebungsvariable verhindert eine zweite
  Runde. Nur aufwaerts; ein Installer aus einem Checkout bleibt. Anlass:
  eventprint nutzte `session:`, und `@latest` lieferte der Proxy noch eine
  Weile als den Stand davor; ein Geraet mit altem Installer haette jedes
  Update an dem unbekannten Feld scheitern lassen.
- Nur Updates beim Start, kein Zeitplan.

## 54. Gewaehlte Dichte in Viertelschritten und Skalierung im Kiosk

Anlass (05.12.2026): Auf dem 10-Zoll-Panel von 1200 x 1920 Pixeln und
135 x 216 mm (226 ppi) waehlte der Kiosk Dichte 1, weil `density` nur die
Diagonale kannte ("7 und 10 Zoll: 1"). Ein 44-Punkte-Ziel war dort 5 mm
gross, die Oberflaeche des Kiosks winzig. eventprint glich das mit einem
eigenen Faktor aus (ppi/132), aber nur fuer seine eigenen Groessen, nicht
fuer die eingebauten Bedienelemente von gift: daher die uneinheitlichen
Schrift- und Buttongroessen. Gewuenscht: eine Skalierung in den
Einstellungen wie unter macOS ("Groesserer Text" bis "Mehr Platz").

Entscheidung des Auftraggebers: gebrochene Stufen statt nur ganzzahliger.
Ganzzahlig blieben auf diesem Panel nur 1 (winzig), 2 und 3 (riesig).

- `gift.StepDensity` rundet eine *gewaehlte* Dichte auf `DensityStep`
  (0,25), von 1 bis `MaxDensity`; `App.SetChosenDensity` setzt sie.
  `RoundDensity` und `App.SetDensity` bleiben fuer den Faktor der
  Plattform, der weiter ganzzahlig gerundet und ggf. ueberabgetastet wird.
- Gewaehlt sind `backend.Config.Density`, `scale` der Benutzerkonfiguration
  (Abschnitt 50) und das neue `backend.SetDensity`, das die Dichte zur
  Laufzeit ersetzt (atomar, ab dem naechsten Frame; 0 zurueck zum Start).
- `game.LayoutF` gibt bei gewaehlter Dichte die Pixel des Bildschirms
  zurueck und haelt den logischen Viewport exakt (`vw`, `vh`, nicht
  ganzzahlig: 1920 / 1,75 = 1097,14). Ein abgeschnittener Viewport haette
  eine Spalte des Bildschirms ohne Hintergrund gelassen und Verdeckung und
  stillen Teil abgeschaltet. Ebitengine skaliert nichts nach.
- `coversFrame` laesst 1/64 Geraetepixel Rand zu: bei 739 Kombinationen aus
  Groesse (300 bis 4000) und Viertelstufe faellt float32 von Viewport mal
  Dichte knapp unter die Kante (361 bei 2,75: 360,99997).
- Was eine gebrochene Dichte kostet: Kanten zwischen zwei Pixeln werden
  geglaettet. Glyphen werden bei der Dichte gerastert und mit Nearest
  gezeichnet, Haarlinien rasten auf ganze Gerätepixel (`snapHairline`).
  Keine Mehrkosten an Fragmenten.
- Kiosk: `densityFor` waehlt nach ppi, ein logisches Pixel je 1/132 Zoll
  (1x eines iPad), auf Viertel gerundet, mindestens 1 und hoechstens so
  viel, dass die kurze Seite 360 logische Pixel behaelt. 800 x 480 auf
  7 Zoll: 1; 1280 x 800 auf 10 Zoll: 1,25; 1920 x 1200 auf 10 Zoll: 1,75;
  1280 x 720 auf 5 Zoll: 2. Einstellungen -> Anzeige -> Skalierung bietet
  zwei Viertel darunter und darueber an (`scaleSteps`), mit "Sieht aus wie
  W x H"; gespeichert als `scale` in kiosk.json, die Dichte des Panels als 0.
- Programme legen sich auf die logische Groesse aus, die der Kiosk ihnen
  gibt, und skalieren nicht selbst nach ppi.

## 55. Kiosk: Systemupdates in zwei Stufen, Werkseinstellungen

Anlass (05.12.2026), Wunsch des Auftraggebers fuer Allgemein in den
Einstellungen des Kiosks:

- Zwei Varianten statt einer. `system.UpdateKind`: `PackageUpdates`
  (`apt-get upgrade --with-new-pkgs`, wie `apt upgrade`, entfernt nichts)
  und `DistributionUpgrade` (`apt-get dist-upgrade`, auf Raspberry Pi OS
  full-upgrade genannt). Bisher installierte Raspberry Pi OS immer mit
  full-upgrade; das ist jetzt die zweite Stufe. `CheckUpdates` und
  `InstallUpdates` nehmen die Art; die Simulation von apt liefert auch
  `Remv`-Zeilen, `Package.Remove`. `Updates.Distribution` schaltet die
  zweite Stufe frei, `Updates.System` die erste.
- Vor jeder Installation ein Warndialog: sinnvoll fuer die Sicherheit,
  kann aber zu Inkompatibilitaeten mit dem Programm und seinen Apps fuehren;
  beim Distributions-Upgrade bis dahin, dass das Programm nicht mehr startet.
- Auf Werkseinstellungen zuruecksetzen: nach dem Warndialog wird
  `Config.DataDir` geleert, `.factory-reset` hineingelegt und neu gestartet.
  `ResetIfRequested` leert beim naechsten Start noch einmal, bevor etwas
  eine Datei oeffnet (`kiosk.New`; ein Programm, das seine Daten vor `Run`
  oeffnet, wie eventprint, ruft es selbst zuerst auf). Was das System
  haelt, bleibt: Netzwerke, Name, Uhr.

## 56. Button-Varianten und Steuerelementgroessen

Zwei Knoepfe nebeneinander mit verschiedenen Hoehen sehen kaputt aus; SwiftUI
laesst es gar nicht erst zu. Darum zwei unabhaengige Werte am `ui.Button`:

- `Variant`: `ButtonProminent` (gefuellte Kapsel in der Toenung mit Glanz,
  weichem Schatten und Lift, Beschriftung `ColorOnAccent`, halbfett),
  `ButtonTinted` (Kapsel in einem Hauch der Toenung, Beschriftung in der
  Toenung), `ButtonPlain` (nur die Beschriftung, Hauch beim Druecken).
  `ButtonAutomatic` ist der bisherige Knopf und bleibt der Standard von
  `ui.Button`, damit kein bestehender Aufruf sein Aussehen aendert.
- `ControlSize`: `ControlRegular` 44 (= `ControlHitTarget`), `ControlLarge`
  52, `ControlExtraLarge` 64; Schrift 17, 17, 20. Keine Groesse darunter:
  44 ist die Untergrenze eines Fingers.
- Die Hoehe haengt allein an der Groesse, nie an der Variante. Das war der
  Fehler in eventprint (hervorgehoben 52 neben getoent 44).
- `Tint` setzt die Farbe der Variante, sonst `ColorAccent`.
- Die Variante faerbt eine Beschriftung aus `Text`, `Icon` oder einem Stapel
  davon, solange sie keine eigene Farbe, Groesse oder Schrift hat. Das ist eine
  bewusste, eng begrenzte Ausnahme von "Styling endet an der View-Grenze",
  wie SwiftUIs foregroundStyle ueber die Umgebung. Was der Aufrufer am Knopf
  oder an der Beschriftung setzt, gewinnt.
- Kapsel heisst: Radius = halbe kuerzere Kante, zur Malzeit, also auch bei
  zweizeiliger Beschriftung. Kosten: ein Quad wie jedes abgerundete
  Rechteck, der Schatten ein zweites im selben Batch, analytisch
  weichgezeichnet. Kein Performanceproblem.
- `ui.Alert` nutzt die Varianten: Abbrechen getoent in `ColorLabel`, die
  Aktion hervorgehoben, Zerstoerendes hervorgehoben in `ColorDanger`.

## 57. Sprache des Geraets und Texte von gift

- `ui.SetLanguage(app, tag)`: die dauerhafte Sprache des Geraets, prozessweit
  wie das Thema. Ihr folgen gifts eigene Texte (Dateiauswahl, Monatsnamen,
  Tastaturbeschriftungen, Bedienhilfen, Diagramme, Videoplayer, Kiosk) und
  das Standardlayout der Bildschirmtastatur, wenn
  `KeyboardLanguages.Default` leer ist. Ohne Aufruf spricht gift Englisch,
  damit Tests nicht von `LANG` abhaengen.
- Davon unabhaengig bleibt die Sprache eines Besuchs (`SetKeyboardHint`,
  Wahl mit der Sprachtaste, `IdleReset`, `ResetKeyboard`), wie in Abschnitt
  zur Tastatur beschlossen.
- Alle Texte sind Ressourcen von github.com/worldiety/i18n in `i18n.Default`
  unter `gift.<paket>.`, Englisch und Deutsch. Das Englische ist
  byte-gleich geblieben. `ui.Texts()` liefert das Buendel, `ui.MonthName` und
  `ui.WeekdayName` die Namen. Fehler aus `kiosk/system`, die eine Person
  beheben kann, sind `system.Problem` mit Art und Wert statt englischer
  Saetze; der Fortschritt einer Installation hat eine `Phase`.
- Die Wetter-Quelle (DWD) bekommt ihre Zuschreibung lokalisiert ueber
  `ProviderInfo.LocalAttribution`, damit das Datenpaket kein ui importiert.

## 58. Einrichtung im Kiosk

- Beim ersten Start zeigt der Kiosk vor allem anderen eine Einrichtung wie
  das "Hallo" des iPad: standardmaessig nur die Sprachwahl
  (`Config.Languages`, sonst Deutsch und Englisch, jede in ihrem eigenen
  Namen). Die Wahl gilt sofort und bleibt in `DataDir`
  (`kiosk.json`: `language`, `setUp`); eine Werkseinstellung fragt wieder.
- Ein Programm bringt eigene Schritte (`Config.Setup.Steps`),
  `kiosk.LanguageStep()` darunter, und `Kiosk.SetupScreen` fuer das gleiche
  Layout. `Config.Setup.Off` laesst sie weg (Tests).
- Allgemein → Sprache aendert die Sprache spaeter. `Config.Language` ist nur
  noch die Sprache vor der ersten Wahl.
- Die gewaehlte Sprache steht auch in `/etc/<name>/kiosk.conf`
  (`language=`), damit der Installer sie spricht.

## 59. Installer-Hintergrund, Startbild und Drehung ab dem Booten

- Ohne Hintergrund in `install.yml` legt die Installation gifts eigenen an:
  `system.DefaultBackground`, eine dunkle Nacht mit vier weichen Lichtern,
  gezeichnet (nicht ausgeliefert), fuer jeden Bildschirm hoch und quer.
- Waehrend des Updates schreibt die Unit ihre Phase nach
  `/run/gift-kiosk-installer/status.json`; der Starter in der Sitzung
  zeichnet sie im unteren Drittel des Hintergrunds (Inter aus
  `font/inter/ttf`, ohne ui) und tauscht swaybg-Instanzen ohne Flackern.
  Sprache: die des Kiosks, sonst die des Systems (`system.Locale`).
- Startbild: ein Plymouth-Theme `gift-kiosk` mit dem Hintergrund (Fuellen
  wie swaybg), `plymouth-set-default-theme -R` nur bei Aenderung.
- Drehung ab dem Booten: der Kiosk selbst, nicht der Installer allein,
  weil die Einstellungen die Drehung aendern. Auf dem Raspberry Pi kommt
  `video=<Ausgang>:panel_orientation=<o>` in `cmdline.txt`
  (Transform 90 = left_side_up, 180 = upside_down, 270 = right_side_up).
  Gemessen auf dem Pi 5 mit DSI-Panel: Kernel setzt die Ausrichtung, fbcon
  dreht (`rotate=3`), Plymouth und die Sitzung landen im nativen Puffer
  gleich herum; wlroots dreht nicht doppelt. Eine fremde `video=`-Option
  fuer denselben Ausgang bleibt unangetastet. `uninstall` macht beides
  rueckgaengig.

## Vorgemerkt: Fokusring als Halo ausserhalb

Zur spaeteren Diskussion (31.10.2026). Der Fokusring sitzt heute innerhalb
des Rahmens (`focusRingGap`), weil ein Ring ausserhalb vom ersten
Scroll-Container, einer Liste oder Tab-Leiste abgeschnitten wuerde. iPadOS
zeichnet den Fokus stattdessen als Halo *ausserhalb* der Ansicht in einer
Ebene darueber (UIFocusHaloEffect); macOS und das Web legen den Ring ebenfalls
nach aussen. Das wuerde die innere Luecke ueberfluessig machen, an der
gescrollter Text abgeschnitten werden muss (siehe Abschnitt 31 und 3db49cd).
Kandidat fuer den Mechanismus: die Top-Ebene (`Element.Overlay`) oder ein
eigener Malschritt ueber dem Inhalt. Betrifft jedes Control mit Ring.

## Quellen der Architekturpruefung

- Nago, untersuchter Stand: https://github.com/worldiety/nago/tree/76fb9e89b1169c9f6bc020a5b31971422898479c
- Nago View-Vertrag: https://github.com/worldiety/nago/blob/76fb9e89b1169c9f6bc020a5b31971422898479c/presentation/core/component.go
- Nago State: https://github.com/worldiety/nago/blob/76fb9e89b1169c9f6bc020a5b31971422898479c/presentation/core/state.go
- Go 1.27, generische Methoden, August 2026: https://go.dev/doc/go1.27
- Ebitengine 2.10/2.10.1: https://ebitengine.org/en/documents/2.10.html
- Ebitengine Desktop-Voraussetzungen: https://ebitengine.org/en/documents/install.html
- Image-Lifecycle und Upload-API: https://github.com/hajimehoshi/ebiten/blob/v2.10.1/image.go
- OpenGL-Upload und glFinish: https://github.com/hajimehoshi/ebiten/blob/v2.10.1/internal/graphicsdriver/opengl/image.go
- Update-/Draw-Vertrag: https://github.com/hajimehoshi/ebiten/blob/v2.10.1/run.go
- Kage-Shadersprache: https://ebitengine.org/en/documents/shader.html
- go-text/typesetting: https://github.com/go-text/typesetting

Die Machbarkeitsbewertung basiert auf Architektur- und Quellpruefung, nicht auf
bereits ausgefuehrten Pi-Benchmarks.
