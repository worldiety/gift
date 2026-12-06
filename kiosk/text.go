package kiosk

import (
	"github.com/worldiety/gift/kiosk/system"
	"strings"
	"time"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts of the kiosk are resources of package i18n, in [i18n.Default]
// under keys that begin with gift.kiosk., in English and German. A program
// adds a language, or changes a text, there, before it makes its kiosk:
//
//	b, _ := i18n.Default.AddLanguage(language.French)
//	b.Update(i18n.Message{Key: "gift.kiosk.settings", Kind: i18n.MessageString, Value: "Réglages"})
//
// The kiosk speaks [Config.Language], or the language of the system's
// locale, or English.

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.kiosk."+key), i18n.Values{language.English: en, language.German: de})
}

func vstr(key, en, de string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("gift.kiosk."+key), i18n.Values{language.English: en, language.German: de})
}

func qstr(key string, en, de i18n.Quantities) i18n.QStrHnd {
	return i18n.MustQuantityString(i18n.Key("gift.kiosk."+key), i18n.QValues{language.English: en, language.German: de})
}

// The frame: the status bar, Control Center, the dock and guided access.
var (
	txtSettings      = str("settings", "Settings", "Einstellungen")
	txtControlCenter = str("control-center", "Control Center", "Kontrollzentrum")
	txtHome          = str("home", "Home", "Home-Bildschirm")
	txtWifi          = str("wifi", "Wi-Fi", "WLAN")
	txtEthernet      = str("ethernet", "Ethernet", "Ethernet")
	txtOn            = str("on", "On", "Ein")
	txtOff           = str("off", "Off", "Aus")
	txtConnected     = str("connected", "Connected", "Verbunden")
	txtNotConnected  = str("not-connected", "Not Connected", "Nicht verbunden")
	txtDarkMode      = str("dark-mode", "Dark Mode", "Dunkelmodus")
	txtDateShort     = vstr("date.short", "{weekday} {day} {month}", "{weekday} {day}. {month}")
	txtDateLong      = vstr("date.long", "{weekday}, {day} {month}", "{weekday}, {day}. {month}")

	txtGuidedAccess    = str("guided", "Guided Access", "Geführter Zugriff")
	txtEndGuided       = str("guided.end", "End Guided Access?", "Geführten Zugriff beenden?")
	txtEndGuidedDetail = str("guided.end.detail", "The device shows its home screen and its apps again.",
		"Das Gerät zeigt wieder seinen Home-Bildschirm und seine Apps.")
	txtEnd             = str("end", "End", "Beenden")
	txtEndGuidedAccess = str("guided.end.button", "End Guided Access", "Geführten Zugriff beenden")

	txtAutomaticDetail = str("appearance.auto.detail", "Automatic is dark from 8 pm to 7 am.",
		"Automatisch ist die Anzeige von 20 bis 7 Uhr dunkel.")
	txtGlass                    = str("glass", "Glass", "Glas")
	txtGlassTint                = str("glass.tint", "Tint of the glass", "Tönung des Glases")
	txtClear                    = str("glass.clear", "Clear", "Klar")
	txtTinted                   = str("glass.tinted", "Tinted", "Getönt")
	txtReduceTransparency       = str("glass.solid", "Reduce Transparency", "Transparenz reduzieren")
	txtReduceTransparencyDetail = str("glass.solid.detail", "Opaque surfaces instead of glass", "Deckende Flächen statt Glas")
)

// The names of the days and the months, short and long, by
// time.Weekday and time.Month - 1.
var (
	txtWeekdays, txtWeekdaysShort [7]i18n.StrHnd
	txtMonths, txtMonthsShort     [12]i18n.StrHnd
)

func init() {
	days := [7][4]string{
		{"Sunday", "Sun", "Sonntag", "So."}, {"Monday", "Mon", "Montag", "Mo."},
		{"Tuesday", "Tue", "Dienstag", "Di."}, {"Wednesday", "Wed", "Mittwoch", "Mi."},
		{"Thursday", "Thu", "Donnerstag", "Do."}, {"Friday", "Fri", "Freitag", "Fr."},
		{"Saturday", "Sat", "Samstag", "Sa."},
	}
	for i, d := range days {
		key := "weekday." + strings.ToLower(d[1])
		txtWeekdays[i] = str(key, d[0], d[2])
		txtWeekdaysShort[i] = str(key+".short", d[1], d[3])
	}
	months := [12][4]string{
		{"January", "Jan", "Januar", "Jan."}, {"February", "Feb", "Februar", "Feb."},
		{"March", "Mar", "März", "März"}, {"April", "Apr", "April", "Apr."},
		{"May", "May", "Mai", "Mai"}, {"June", "Jun", "Juni", "Juni"},
		{"July", "Jul", "Juli", "Juli"}, {"August", "Aug", "August", "Aug."},
		{"September", "Sep", "September", "Sept."}, {"October", "Oct", "Oktober", "Okt."},
		{"November", "Nov", "November", "Nov."}, {"December", "Dec", "Dezember", "Dez."},
	}
	for i, m := range months {
		key := "month." + strings.ToLower(m[1])
		txtMonths[i] = str(key, m[0], m[2])
		txtMonthsShort[i] = str(key+".short", m[1], m[3])
	}
}

// The phases of an installation.
var (
	txtDownloading       = str("progress.downloading", "Downloading the updates …", "Updates werden geladen …")
	txtInstallingPackage = vstr("progress.installing", "Installing {name} …", "{name} wird installiert …")
	txtFinished          = str("progress.finished", "Done", "Fertig")
)

// The setup and the language of the device.
var (
	txtSetupHello    = str("setup.hello", "Hello", "Hallo")
	txtSetupLanguage = str("setup.language", "Choose the language of this device.", "Wähle die Sprache dieses Geräts.")
	txtContinue      = str("continue", "Continue", "Weiter")
	txtBack          = str("back", "Back", "Zurück")
	txtLanguage      = str("language", "Language", "Sprache")
	txtLanguageNote  = str("language.footer", "The language of the settings, of the program where it speaks it, and of the keyboard.",
		"Die Sprache der Einstellungen, des Programms, soweit es sie spricht, und der Tastatur.")
)

// The settings: the titles of their pages and what the pages say.
var (
	txtAbout           = str("about", "About", "Info")
	txtName            = str("name", "Name", "Name")
	txtNetwork         = str("network", "Network", "Netzwerk")
	txtOtherNetwork    = str("other-network", "Other Network", "Anderes Netzwerk")
	txtInterface       = str("interface", "Interface", "Schnittstelle")
	txtGeneral         = str("general", "General", "Allgemein")
	txtSoftwareUpdate  = str("software-update", "Software Update", "Softwareupdate")
	txtStorage         = str("storage", "Storage", "Speicher")
	txtDateTime        = str("date-time", "Date & Time", "Datum & Uhrzeit")
	txtTimeZone        = str("time-zone", "Time Zone", "Zeitzone")
	txtStartup         = str("startup", "Startup", "Systemstart")
	txtDisplay         = str("display", "Display", "Anzeige")
	txtPasscode        = str("passcode", "Passcode", "Code")
	txtReadOnly        = str("err.read-only", "This system can only be viewed here.", "Dieses System kann hier nur angesehen werden.")
	txtUnsupported     = str("err.unsupported", "This system does not support this.", "Dieses System unterstützt das nicht.")
	txtWrongPassword   = str("err.wrong-password", "The password is wrong.", "Das Passwort ist falsch.")
	txtNeedsAdmin      = str("err.needs-admin", "This needs the password of an administrator.", "Dafür ist das Passwort eines Administrators nötig.")
	txtNotIPv4         = vstr("err.not-ipv4", "“{value}” is not an IPv4 address.", "„{value}“ ist keine IPv4-Adresse.")
	txtNotMask         = vstr("err.not-mask", "“{value}” is not a subnet mask.", "„{value}“ ist keine Subnetzmaske.")
	txtPINLength       = str("err.pin-length", "A passcode has 4 or 6 digits.", "Ein Code hat 4 oder 6 Ziffern.")
	txtPINDigits       = str("err.pin-digits", "A passcode has only digits.", "Ein Code besteht nur aus Ziffern.")
	txtPINRepeated     = str("err.pin-repeated", "A passcode of one digit repeated is too easy to guess.", "Ein Code aus einer wiederholten Ziffer ist zu leicht zu erraten.")
	txtCancel          = str("cancel", "Cancel", "Abbrechen")
	txtDelete          = str("delete", "Delete", "Löschen")
	txtYes             = str("yes", "Yes", "Ja")
	txtNo              = str("no", "No", "Nein")
	txtNone            = str("none", "None", "Keine")
	txtSearch          = str("search", "Search", "Suchen")
	txtSave            = str("save", "Save", "Sichern")
	txtProgram         = str("program", "Program", "Programm")
	txtData            = str("data", "Data", "Daten")
	txtSystem          = str("system", "System", "System")
	txtAvailable       = str("available", "Available", "Verfügbar")
	txtChecking        = str("checking", "Checking…", "Wird geprüft …")
	txtInstalled       = str("installed", "Installed", "Installiert")
	txtKiosk           = str("kiosk", "Kiosk", "Kiosk")
	txtDesktop         = str("desktop", "Desktop", "Desktop")
	txtUpToDate        = vstr("up-to-date", "{name} is up to date.", "{name} ist aktuell.")
	txtDigits          = vstr("digits", "{n} digits", "{n} Ziffern")
	txtBytes           = vstr("bytes", "{n} bytes", "{n} Byte")
	txtUptimeDays      = vstr("uptime.days", "{d} d {h} h", "{d} T {h} Std.")
	txtUptimeHours     = vstr("uptime.hours", "{h} h {m} min", "{h} Std. {m} Min.")
	txtUptimeMinutes   = vstr("uptime.minutes", "{m} min", "{m} Min.")
	txtOperatingSystem = str("os", "Operating System", "Betriebssystem")
	txtKernel          = str("kernel", "Kernel", "Kernel")
	txtModel           = str("model", "Model", "Modell")
	txtSerial          = str("serial", "Serial Number", "Seriennummer")
	txtCores           = vstr("cores", "{cpu}, {n} cores", "{cpu}, {n} Kerne")
	txtProcessor       = str("processor", "Processor", "Prozessor")
	txtMemory          = str("memory", "Memory", "Arbeitsspeicher")
	txtCapacity        = str("capacity", "Capacity", "Kapazität")
	txtUptime          = str("uptime", "Uptime", "Laufzeit")
	txtTemperature     = str("temperature", "Temperature", "Temperatur")
	txtPowerSupply     = str("power-supply", "Power Supply", "Stromversorgung")
	txtUndervoltage    = str("undervoltage", "Undervoltage since start", "Unterspannung seit dem Start")
	txtProcessorSpeed  = str("processor-speed", "Processor Speed", "Prozessortakt")
	txtThrottled       = str("throttled", "Throttled since start", "Gedrosselt seit dem Start")
	txtMACAddress      = vstr("mac-address", "{iface} Address", "{iface}-Adresse")
	txtIPAddressOf     = vstr("ip-address-of", "{iface} IP Address", "{iface}-IP-Adresse")
	txtNameFooter      = str("name.footer", "The name of the device on the network: letters, digits and hyphens.",
		"Der Name des Geräts im Netzwerk: Buchstaben, Ziffern und Bindestriche.")

	txtRestart            = str("restart", "Restart", "Neu starten")
	txtShutDown           = str("shut-down", "Shut Down", "Ausschalten")
	txtRestartAsk         = str("restart.ask", "Restart the device?", "Gerät neu starten?")
	txtRestartDetail      = str("restart.detail", "The program is closed and starts again with the device.", "Das Programm wird beendet und startet mit dem Gerät neu.")
	txtRestarting         = str("restarting", "Restarting…", "Wird neu gestartet …")
	txtShutDownAsk        = str("shut-down.ask", "Shut down the device?", "Gerät ausschalten?")
	txtShutDownDetail     = str("shut-down.detail", "It stays off until its power is switched off and on again.", "Es bleibt aus, bis seine Stromversorgung aus- und wieder eingeschaltet wird.")
	txtShuttingDown       = str("shutting-down", "Shutting down…", "Wird ausgeschaltet …")
	txtFactoryReset       = str("factory-reset", "Reset to Factory Settings", "Auf Werkseinstellungen zurücksetzen")
	txtFactoryResetAsk    = str("factory-reset.ask", "Reset to Factory Settings?", "Auf Werkseinstellungen zurücksetzen?")
	txtFactoryResetDetail = vstr("factory-reset.detail", "Everything {title} keeps on this device is deleted: its data, its settings and the passcode. The device then restarts. This cannot be undone.",
		"Alles, was {title} auf diesem Gerät speichert, wird gelöscht: seine Daten, seine Einstellungen und der Code. Danach startet das Gerät neu. Das lässt sich nicht rückgängig machen.")
	txtFactoryResetFooter = vstr("factory-reset.footer", "Deletes the private directory of {title} and restarts the device. The networks the device knows stay.",
		"Löscht das private Verzeichnis von {title} und startet das Gerät neu. Die bekannten Netzwerke bleiben erhalten.")
	txtReset            = str("reset", "Reset", "Zurücksetzen")
	txtResetting        = str("resetting", "Resetting…", "Wird zurückgesetzt …")
	txtUsedOf           = vstr("used-of", "{used} of {total} used", "{used} von {total} belegt")
	txtFree             = str("free", "Free", "Frei")
	txtFreed            = vstr("freed", "Freed {size}.", "{size} freigegeben.")
	txtCleanUp          = str("clean-up", "Clean Up Temporary Files", "Temporäre Dateien aufräumen")
	txtCleaningUp       = str("cleaning-up", "Cleaning Up…", "Wird aufgeräumt …")
	txtCleanFooter      = vstr("clean.footer", "Downloaded packages, old logs and expired temporary files: about {size}.", "Geladene Pakete, alte Protokolle und abgelaufene temporäre Dateien: etwa {size}.")
	txtFreeOf           = vstr("free-of", "{free} free of {total}", "{free} von {total} frei")
	txtOtherVolumes     = str("other-volumes", "Other Volumes", "Weitere Datenträger")
	txtPrograms         = str("programs", "Programs", "Programme")
	txtTemporary        = str("temporary", "Temporary", "Temporär")
	txtSetAutomatically = str("set-automatically", "Set Automatically", "Automatisch einstellen")
	txtClockFooter      = str("clock.footer", "The clock is set from time servers on the network. A device without a clock of its own starts with the last time it saved until it reaches one.",
		"Die Uhr wird von Zeitservern im Netzwerk gestellt. Ein Gerät ohne eigene Uhr beginnt mit der zuletzt gesicherten Zeit, bis es einen erreicht.")
	txtSynchronized = str("synchronized", "Synchronized", "Synchronisiert")
	txtTime         = str("time", "Time", "Uhrzeit")
	txtLight        = str("light", "Light", "Hell")
	txtDark         = str("dark", "Dark", "Dunkel")
	txtAppearance   = str("appearance", "Appearance", "Erscheinungsbild")
	txtBrightness   = str("brightness", "Brightness", "Helligkeit")
	txtRotation     = str("rotation", "Rotation", "Drehung")
	txtScreenSize   = vstr("screen-size", "{output}, {w} × {h} pixels", "{output}, {w} × {h} Pixel")
	txtInches       = vstr("inches", ", {in} inches", ", {in} Zoll")
	txtScale        = str("scale", "Scale", "Skalierung")
	txtMoreSpace    = str("scale.space", "More Space", "Mehr Platz")
	txtLarger       = str("scale.larger", "Larger", "Größer")
	txtPercent      = vstr("percent", "{n}%", "{n} %")
	txtScaleFooter  = vstr("scale.footer", "Looks like {w} × {h}. Default for this screen: {std}.",
		"Sieht aus wie {w} × {h}. Standard für diesen Bildschirm: {std}.")
)

// The network.
var (
	txtNoWireless    = str("no-wireless", "This device has no wireless interface.", "Dieses Gerät hat keine WLAN-Schnittstelle.")
	txtNoWired       = str("no-wired", "This device has no wired interface.", "Dieses Gerät hat keine kabelgebundene Schnittstelle.")
	txtJoining       = str("joining", "Joining…", "Verbinden …")
	txtKnownNetwork  = str("known-network", "Known network", "Bekanntes Netzwerk")
	txtOther         = str("other", "Other…", "Anderes …")
	txtNetworks      = str("networks", "Networks", "Netzwerke")
	txtSearching     = str("networks.searching", "Networks — searching…", "Netzwerke – Suche läuft …")
	txtSearchAgain   = str("search-again", "Search Again", "Erneut suchen")
	txtEnterPassword = vstr("enter-password", "Enter the password for “{ssid}”", "Passwort für „{ssid}“ eingeben")
	txtPassword      = str("password", "Password", "Passwort")
	txtJoin          = str("join", "Join", "Verbinden")
	txtForget        = str("forget", "Forget This Network", "Dieses Netzwerk ignorieren")
	txtJoinFooter    = str("join.footer", "For a network that does not show in the list. Leave the password empty for an open one.",
		"Für ein Netzwerk, das nicht in der Liste steht. Für ein offenes Netzwerk bleibt das Passwort leer.")
	txtManualSuffix = str("manual-suffix", " · Manual", " · Manuell")
	txtInterfaces   = str("interfaces", "Interfaces", "Schnittstellen")
	txtUnplugged    = str("unplugged", "Cable unplugged", "Kabel nicht eingesteckt")
	txtConnecting   = str("connecting", "Connecting…", "Verbindet …")
	txtStatus       = str("status", "Status", "Status")
	txtConnection   = str("connection", "Connection", "Verbindung")
	txtHardwareAddr = str("hardware-address", "Hardware Address", "Hardwareadresse")
	txtApplying     = str("applying", "Applying…", "Wird angewendet …")
	txtConfigureIP  = str("configure-ip", "Configure IP", "IP konfigurieren")
	txtAutomatic    = str("automatic", "Automatic", "Automatisch")
	txtManual       = str("manual", "Manual", "Manuell")
	txtIPAddress    = str("ip-address", "IP Address", "IP-Adresse")
	txtSubnetMask   = str("subnet-mask", "Subnet Mask", "Subnetzmaske")
	txtRouter       = str("router", "Router", "Router")
	txtIPv4         = str("ipv4", "IPv4 Address", "IPv4-Adresse")
	txtIPv4Footer   = str("ipv4.footer", "With Automatic the address comes from the router of the network (DHCP).", "Bei „Automatisch“ kommt die Adresse vom Router des Netzwerks (DHCP).")
	txtDNS          = str("dns", "DNS", "DNS")
	txtDNSFooter    = str("dns.footer", "Name servers separated by commas; empty takes those of the network.", "Nameserver durch Kommas getrennt; leer übernimmt die des Netzwerks.")
	txtApply        = str("apply", "Apply", "Anwenden")
	txtKeepAsk      = str("keep.ask", "Keep these network settings?", "Diese Netzwerkeinstellungen behalten?")
	txtKeepDetail   = vstr("keep.detail", "If the device cannot be reached any more, the old settings come back by themselves after {n} seconds.",
		"Ist das Gerät nicht mehr erreichbar, kehren die alten Einstellungen nach {n} Sekunden von selbst zurück.")
	txtKeep   = str("keep", "Keep", "Behalten")
	txtRevert = str("revert", "Revert", "Zurücksetzen")
)

// Updates, the startup and the passcode.
var (
	txtSupplier     = str("updates.supplier", "The updates of this device are managed by its supplier.", "Die Updates dieses Geräts verwaltet sein Anbieter.")
	txtCheckUpdates = str("check-updates", "Check for Updates", "Nach Updates suchen")
	txtThisProgram  = str("this-program", "This Program", "Dieses Programm")
	txtSource       = str("source", "Source", "Quelle")
	txtRevision     = str("revision", "Revision", "Revision")
	txtSourceNote   = vstr("source.footer", "The kiosk installer updates {title} from its repository at every start of the device. A failed update leaves it as it is.",
		"Der Kiosk-Installer aktualisiert {title} bei jedem Start des Geräts aus seinem Repository. Ein fehlgeschlagenes Update lässt es, wie es ist.")
	txtRestartUpdate       = str("restart-update", "Restart and Update", "Neu starten und aktualisieren")
	txtRestartUpdateDetail = vstr("restart-update.detail", "The device starts again and brings {title} up to date first, which can take a few minutes.",
		"Das Gerät startet neu und bringt {title} vorher auf den neuesten Stand; das kann einige Minuten dauern.")
	txtCheckingUpd    = str("checking-updates", "Checking for updates…", "Suche nach Updates …")
	txtInstallUpdates = qstr("install-updates",
		i18n.Quantities{One: "Install 1 Update", Other: "Install {n} Updates"},
		i18n.Quantities{One: "1 Update installieren", Other: "{n} Updates installieren"})
	txtPiFooter       = str("updates.pi", "Raspberry Pi calls it full-upgrade and recommends it to keep Raspberry Pi OS up to date.", "Raspberry Pi nennt es full-upgrade und empfiehlt es, um Raspberry Pi OS aktuell zu halten.")
	txtPackagesFooter = str("updates.packages", "Newer versions of the installed packages (apt upgrade). No package is removed.",
		"Neuere Versionen der installierten Pakete (apt upgrade). Kein Paket wird entfernt.")
	txtPackages     = str("updates.packages.title", "System Packages", "Systempakete")
	txtDistribution = str("updates.dist", "Distribution Upgrade", "Distributions-Upgrade")
	txtDistFooter   = str("updates.dist.footer", "Also installs and removes what the changed dependencies of the system ask for, such as a new kernel (apt dist-upgrade).",
		"Installiert und entfernt auch, was geänderte Abhängigkeiten des Systems verlangen, etwa einen neuen Kernel (apt dist-upgrade).")
	txtDistCheck   = str("updates.dist.check", "Check for a Distribution Upgrade", "Nach Distributions-Upgrade suchen")
	txtDistInstall = qstr("updates.dist.install",
		i18n.Quantities{One: "Upgrade 1 Package", Other: "Upgrade {n} Packages"},
		i18n.Quantities{One: "1 Paket aktualisieren", Other: "{n} Pakete aktualisieren"})
	txtRemoved        = str("updates.removed", "removed", "wird entfernt")
	txtInstall        = str("install", "Install", "Installieren")
	txtInstallAsk     = str("updates.ask", "Install the Updates?", "Updates installieren?")
	txtInstallWarning = vstr("updates.warning", "Installing updates of the operating system can be wise for its security. They can also make the system incompatible with {title} and its apps. Do not switch the device off meanwhile.",
		"Updates des Betriebssystems zu installieren kann aus Sicherheitsgründen sinnvoll sein. Sie können das System aber auch inkompatibel mit {title} und seinen Apps machen. Schalte das Gerät währenddessen nicht aus.")
	txtDistAsk     = str("updates.dist.ask", "Upgrade the Distribution?", "Distributions-Upgrade installieren?")
	txtDistWarning = vstr("updates.dist.warning", "A distribution upgrade can be wise for the security of the system, and it changes more than updates do: the kernel, the firmware and the libraries the apps rely on. It can make the system incompatible with {title} and its apps, up to {title} no longer starting. Do not switch the device off meanwhile.",
		"Ein Distributions-Upgrade kann aus Sicherheitsgründen sinnvoll sein und ändert mehr als Updates: den Kernel, die Firmware und die Bibliotheken, auf die sich die Apps verlassen. Es kann das System inkompatibel mit {title} und seinen Apps machen, bis dahin, dass {title} nicht mehr startet. Schalte das Gerät währenddessen nicht aus.")
	txtUpdatesDone    = str("updates.done", "The updates are installed.", "Die Updates sind installiert.")
	txtAfterRestart   = str("updates.restart", "Some updates take effect after a restart.", "Einige Updates wirken erst nach einem Neustart.")
	txtRestartNow     = str("restart-now", "Restart Now", "Jetzt neu starten")
	txtUpgradeTo      = vstr("upgrade-to", "Upgrade to {name}", "Auf {name} aktualisieren")
	txtUpgradeAsk     = vstr("upgrade.ask", "Upgrade to {name}?", "Auf {name} aktualisieren?")
	txtUpgradeDetail  = str("upgrade.detail", "It takes long, and the device restarts when it is done. Do not switch it off meanwhile.", "Das dauert lange, und das Gerät startet danach neu. Schalte es währenddessen nicht aus.")
	txtUpgrade        = str("upgrade", "Upgrade", "Aktualisieren")
	txtUpgrading      = str("upgrading", "Upgrading… This takes a long time.", "Wird aktualisiert … Das dauert lange.")
	txtUpgradeDone    = str("upgrade.done", "The upgrade is done; restart the device.", "Die Aktualisierung ist fertig; starte das Gerät neu.")
	txtNewRelease     = str("new-release", "New Release", "Neue Version")
	txtReleaseUpgrade = str("release-upgrade", "Release Upgrade", "Versionsupgrade")
	txtStartInto      = str("start-into", "Start Into", "Starten in")
	txtFullScreen     = str("full-screen", "Full screen, as the kiosk of this device", "Bildschirmfüllend, als Kiosk dieses Geräts")
	txtDesktopOf      = vstr("desktop-of", "The desktop of {name}", "Der Desktop von {name}")
	txtToDesktopNote  = str("to-desktop.footer", "Ends the kiosk and starts the desktop now. The setting above decides what the device starts into the next time.",
		"Beendet den Kiosk und startet jetzt den Desktop. Die Einstellung darüber entscheidet, womit das Gerät beim nächsten Mal startet.")
	txtToDesktop   = str("to-desktop", "Switch to the Desktop Now", "Jetzt zum Desktop wechseln")
	txtToKioskNote = str("to-kiosk.footer", "Ends the desktop and starts the kiosk now.", "Beendet den Desktop und startet jetzt den Kiosk.")
	txtToKiosk     = str("to-kiosk", "Start the Kiosk Now", "Kiosk jetzt starten")
	txtInstaller   = str("installer", "Kiosk Installer", "Kiosk-Installer")
	txtInstallNote = vstr("install.footer", "Run this on the device, which needs Go, to install {title} from its repository as the kiosk: it then starts full screen, as root, in the place of the desktop, and is brought up to date at every start. The desktop can be chosen here again.",
		"Auf dem Gerät ausführen, das Go braucht, um {title} aus seinem Repository als Kiosk zu installieren: Es startet dann bildschirmfüllend als root anstelle des Desktops und wird bei jedem Start aktualisiert. Der Desktop lässt sich hier wieder wählen.")

	txtPINFixed      = str("pin.fixed", "The passcode of this device is set by the program and cannot be changed here.", "Der Code dieses Geräts ist vom Programm festgelegt und kann hier nicht geändert werden.")
	txtChangePIN     = str("pin.change", "Change Passcode", "Code ändern")
	txtPINOff        = str("pin.off", "Turn Passcode Off", "Code deaktivieren")
	txtPINOn         = str("pin.on", "Turn Passcode On", "Code aktivieren")
	txtRequirePIN    = str("pin.require", "Require Passcode For", "Code erforderlich für")
	txtRequireFooter = str("pin.require.footer", "Settings asks for the passcode before anything opens; the others ask before their pages.",
		"„Einstellungen“ fragt nach dem Code, bevor sich etwas öffnet; die anderen vor ihren Seiten.")
	txtPINFooter = str("pin.footer", "A passcode keeps the settings from guests. After four wrong attempts it waits, longer each time.",
		"Ein Code schützt die Einstellungen vor Gästen. Nach vier Fehlversuchen wartet er, jedes Mal länger.")
	txtEnterPIN    = str("pin.enter", "Enter Passcode", "Code eingeben")
	txtNewPIN      = str("pin.new", "Enter a New Passcode", "Neuen Code eingeben")
	txtVerifyPIN   = str("pin.verify", "Verify the New Passcode", "Neuen Code bestätigen")
	txtPINMismatch = str("pin.mismatch", "The passcodes did not match. Try again.", "Die Codes stimmen nicht überein. Versuche es erneut.")
	txtUseDigits   = vstr("pin.use-digits", "Use a {n}-Digit Passcode", "{n}-stelligen Code verwenden")
	txtWrongPIN    = qstr("pin.wrong",
		i18n.Quantities{One: "Wrong passcode. 1 failed attempt.", Other: "Wrong passcode. {n} failed attempts."},
		i18n.Quantities{One: "Falscher Code. 1 Fehlversuch.", Other: "Falscher Code. {n} Fehlversuche."})
	txtLockedMinutes = qstr("pin.locked.minutes",
		i18n.Quantities{One: "Too many failed attempts. Try again in 1 minute.", Other: "Too many failed attempts. Try again in {n} minutes."},
		i18n.Quantities{One: "Zu viele Fehlversuche. Versuche es in 1 Minute erneut.", Other: "Zu viele Fehlversuche. Versuche es in {n} Minuten erneut."})
	txtLockedHours = vstr("pin.locked.hours", "Too many failed attempts. Try again in {n} hours.", "Zu viele Fehlversuche. Versuche es in {n} Stunden erneut.")
)

// problemTexts are the problems of package system as the settings say
// them; {value} and {other} are those of [system.Problem].
var problemTexts = map[system.ProblemKind]i18n.VarStrHnd{
	system.HostnameLength: vstr("problem.hostname-length", "A name has 1 to 63 characters.", "Ein Name hat 1 bis 63 Zeichen."),
	system.HostnameHyphen: vstr("problem.hostname-hyphen", "A name does not start or end with a hyphen.",
		"Ein Name beginnt und endet nicht mit einem Bindestrich."),
	system.HostnameCharacter: vstr("problem.hostname-character", "A name has only letters, digits and hyphens, not “{value}”.",
		"Ein Name hat nur Buchstaben, Ziffern und Bindestriche, nicht „{value}“."),
	system.NotIPv4:        txtNotIPv4,
	system.AddressMissing: vstr("problem.address-missing", "A manual configuration needs an IPv4 address.", "Eine manuelle Konfiguration braucht eine IPv4-Adresse."),
	system.PrefixLength:   vstr("problem.prefix", "{value} is not a prefix length of IPv4.", "{value} ist keine Präfixlänge von IPv4."),
	system.RouterNotIPv4:  vstr("problem.router", "The router {value} is not an IPv4 address.", "Der Router {value} ist keine IPv4-Adresse."),
	system.RouterOutside:  vstr("problem.router-subnet", "The router {value} is not in the subnet {other}.", "Der Router {value} liegt nicht im Subnetz {other}."),
	system.NotJoined:      vstr("problem.not-joined", "The network could not be joined.", "Die Verbindung mit dem Netzwerk ist fehlgeschlagen."),
	system.NoConnection: vstr("problem.no-connection", "{value} has no connection to configure; join a network first.",
		"{value} hat noch keine Verbindung, die sich einrichten ließe; verbinde dich zuerst mit einem Netzwerk."),
}

// systemTexts are what the system says in English that the settings show.
var systemTexts = map[string]i18n.StrHnd{
	"System":    txtSystem,
	"Programs":  txtPrograms,
	"Data":      txtData,
	"Temporary": txtTemporary,
	"Raspberry Pi OS is upgraded to a new release by installing a new image; Raspberry Pi does not support upgrading in place.": str("release.pi",
		"Raspberry Pi OS is upgraded to a new release by installing a new image; Raspberry Pi does not support upgrading in place.",
		"Raspberry Pi OS wird durch ein neues Image auf eine neue Version gebracht; Raspberry Pi unterstützt kein Upgrade an Ort und Stelle."),
	"Raspberry Pi OS is upgraded to a new release by installing a new image.": str("release.pi.short",
		"Raspberry Pi OS is upgraded to a new release by installing a new image.",
		"Raspberry Pi OS wird durch ein neues Image auf eine neue Version gebracht."),
	"Upgrading the release": str("release.upgrading", "Upgrading the release", "Version wird aktualisiert"),
	"do-release-upgrade is not installed (package ubuntu-release-upgrader-core).": str("release.no-tool",
		"do-release-upgrade is not installed (package ubuntu-release-upgrader-core).",
		"do-release-upgrade ist nicht installiert (Paket ubuntu-release-upgrader-core)."),
	"Upgrading the release in place is supported on Ubuntu only.": str("release.ubuntu-only",
		"Upgrading the release in place is supported on Ubuntu only.",
		"Ein Versionsupgrade an Ort und Stelle wird nur unter Ubuntu unterstützt."),
}

// matchLanguage is want as far as there are texts in it, English
// otherwise.
func matchLanguage(want language.Tag) language.Tag {
	if want == language.Und {
		return language.English
	}
	if t, ok := i18n.Default.MatchTag(want); ok {
		if b, _ := t.Base(); b.String() == "de" || b.String() == "en" || hasBundle(t) {
			return t
		}
	}
	return language.English
}

func hasBundle(t language.Tag) bool {
	_, ok := i18n.Default.Bundle(t)
	return ok
}

// Bundle is the bundle of the language of the device, for the texts of the
// program in the same language. It changes with [Kiosk.SetLanguage]; a view
// that looks its texts up in it at every build follows.
func (k *Kiosk) Bundle() *i18n.Bundle { return k.bundle }

// Language is the language of the device as the kiosk speaks it: the one
// chosen, or English where there are no texts in it. See [Kiosk.SetLanguage].
func (k *Kiosk) Language() language.Tag { return k.lang }

// text is a text the program gave the kiosk, a title or the text of a
// status item, in the language of the kiosk: a program that wants it to
// follow the language passes the handle of an i18n text as a string, as
// i18n's StrHnd.String() writes it, "@123"; anything else is shown as it
// is. See [App.Title].
func (k *Kiosk) text(s string) string {
	if s == "" {
		return ""
	}
	return k.bundle.Resolve(s)
}

// tr is a text in the language of the kiosk.
func (k *Kiosk) tr(h i18n.StrHnd) string { return h.Get(k.bundle) }

// trv is a text with values in the language of the kiosk.
func (k *Kiosk) trv(h i18n.VarStrHnd, attrs ...i18n.Attr) string { return h.Get(k.bundle, attrs...) }

// trn is a text of a number of things in the language of the kiosk; the
// number is {n}.
func (k *Kiosk) trn(h i18n.QStrHnd, n int) string {
	return h.Get(k.bundle, float64(n), i18n.Int("n", n))
}

// progressText is what an installation does, in the language of the
// kiosk where the phase says it, else in the words of the package manager.
func (k *Kiosk) progressText(p system.Progress) string {
	switch {
	case p.Phase == system.Downloading:
		return k.tr(txtDownloading)
	case p.Phase == system.Installing && p.Package != "":
		return k.trv(txtInstallingPackage, i18n.String("name", p.Package))
	case p.Phase == system.Finished:
		return k.tr(txtFinished)
	}
	return k.systemText(p.Status)
}

// systemText is what the system said, in the language of the kiosk where
// the kiosk knows it.
func (k *Kiosk) systemText(s string) string {
	if h, ok := systemTexts[s]; ok {
		return k.tr(h)
	}
	return s
}

// dateShort is a date as the status bar shows it, "Tue 1 Dec".
func (k *Kiosk) dateShort(t time.Time) string {
	return k.trv(txtDateShort, i18n.String("weekday", k.tr(txtWeekdaysShort[t.Weekday()])),
		i18n.Int("day", t.Day()), i18n.String("month", k.tr(txtMonthsShort[t.Month()-1])))
}

// dateLong is a date as Control Center shows it, "Tuesday, 1 December".
func (k *Kiosk) dateLong(t time.Time) string {
	return k.trv(txtDateLong, i18n.String("weekday", k.tr(txtWeekdays[t.Weekday()])),
		i18n.Int("day", t.Day()), i18n.String("month", k.tr(txtMonths[t.Month()-1])))
}

// number is v with its decimals in the language of the kiosk.
func (k *Kiosk) number(v float64, decimals int) string {
	return i18n.FormatFloat(k.lang, v, decimals, "")
}
