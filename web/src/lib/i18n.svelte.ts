const en = {
  items: "Items", labels: "Labels", owners: "Owners", settings: "Settings",
  save: "Save", cancel: "Cancel", delete: "Delete", edit: "Edit", add: "Add", close: "Close", back: "Back",
  loading: "Loading…", retry: "Try again",

  connectTitle: "Connect to your TRixie",
  connectText: "Scan your access QR code. It tells the app where your data is and unlocks it.",
  scan: "Scan with the camera", scanFile: "Choose a picture", pasteLink: "Or paste the access link", connect: "Connect",
  notAccess: "This is not a TRixie access code.",
  noCamera: "The camera is not available. Choose a picture or paste the link instead.",
  noQrInPicture: "There is no readable QR code in this picture.",
  confirmTitle: "Connect to “{name}”?", confirmText: "Your data is stored on {server}.",

  search: "Search code, description or owner", newItem: "New item", noItems: "No items yet. Add the first thing you do not want to lose.",
  noMatches: "Nothing matches your search.", needOwner: "Add an owner first, so finders know whom to contact.", addOwner: "Add owner",
  code: "Code", numbering: "Numbering", ownCode: "Own code", quantity: "Quantity", description: "Description",
  descriptionHint: "Finders see this text.", printed: "Label printed", notPrinted: "No label yet",
  deleteItem: "Delete {name}? Its stickers will stop working.", openFinder: "Show what finders see",
  editItem: "Edit item",

  ownerNew: "New owner", ownerEdit: "Edit owner", name: "Name", email: "Email", phone: "Phone",
  phoneHint: "With country code, like +49 170 1234567", contactBy: "Finders can use",
  call: "Call", sms: "SMS", whatsapp: "WhatsApp", noOwners: "No owners yet.", deleteOwner: "Delete {name}?",

  labelsNone: "All items have labels.", showPrinted: "Also show items with labels", selectAll: "Select all",
  printN: "Print {n} labels", print1: "Print 1 label", printing: "Printing…", connectPrinter: "Connect printer", disconnectPrinter: "Disconnect printer",
  printerReady: "Printer connected", printerNone: "No printer connected",
  noSerial: "This browser cannot print directly. Use Chrome, Edge or Opera on a computer, or save the labels as pictures.",
  cut: "Feed and cut", savePng: "Save as picture",
  confirmPrint: "Did all labels come out correctly?", confirmPrintText: "Then they are marked as printed.",
  yesPrinted: "Yes, mark as printed", noPrinted: "No",
  tooNarrow: "The QR code does not fit on {tape} mm tape. Choose a wider one in the settings.",
  wrongTape: "The printer has {loaded} mm tape, but the labels are made for {expected} mm.",
  noTape: "There is no tape in the printer.",
  printerError: "The printer reports: {errors}", printerSilent: "The printer does not answer. Is it switched on?",
  "no-media": "no tape", "tape-end": "end of tape", "cutter-jam": "cutter jammed", "transmission-error": "transmission error",
  "cover-open": "cover open", "wrong-media": "wrong tape", "buffer-overflow": "too much data",

  workspace: "Workspace", tape: "Tape width", labelText: "Text on the label", textNone: "QR code only", textCode: "Code",
  textDescription: "Code and description", halfCut: "Half-cut between labels, so they peel off one by one",
  preview: "Preview", saved: "Saved",
  prefixes: "Numbering", prefixesText: "A prefix numbers new items automatically, like KEY-1, KEY-2.", prefix: "Prefix", next: "next: {code}",
  deletePrefix: "Delete the prefix {name}? Existing items keep their codes.",
  access: "Access", accessText: "Every device can have its own access code. Delete a code if you lose the device.",
  newAccess: "New access code", accessName: "For which device?", thisDevice: "this device",
  accessOnce: "Scan this with the other device now. It is not shown again. Whoever has it can manage this workspace.",
  copyLink: "Copy link", copied: "Copied", deleteKey: "Delete the access “{name}”? That device is locked out.",
  connections: "Connections on this device", current: "current", switch: "Switch", disconnect: "Remove", addConnection: "Connect to another one",
  removeConnection: "Remove “{name}” from this device? You need an access code to connect again.",
  backup: "Backup", backupText: "Everything except the access codes, ready to import into another installation.", download: "Download backup",
  language: "Language",

  "error.offline": "The server cannot be reached.", "error.unauthorized": "This access code is no longer valid.",
  "error.code_taken": "This code is already in use.", "error.owner_in_use": "This owner still has items.",
  "error.prefix_exists": "This prefix already exists.", "error.last_key": "The last access code cannot be deleted.",
  "error.busy": "Someone else is changing the same data. Please try again.", "error.not_found": "This no longer exists.",
  "error.internal": "Something went wrong on the server.", "error.invalid": "Please check your input: {message}",
};

export type TextKey = keyof typeof en;

const de: Record<TextKey, string> = {
  items: "Gegenstände", labels: "Etiketten", owners: "Besitzer", settings: "Einstellungen",
  save: "Speichern", cancel: "Abbrechen", delete: "Löschen", edit: "Bearbeiten", add: "Hinzufügen", close: "Schließen", back: "Zurück",
  loading: "Lädt …", retry: "Erneut versuchen",

  connectTitle: "Mit deinem TRixie verbinden",
  connectText: "Scanne deinen Zugangs-QR-Code. Er sagt der App, wo deine Daten liegen, und schaltet sie frei.",
  scan: "Mit der Kamera scannen", scanFile: "Bild auswählen", pasteLink: "Oder Zugangslink einfügen", connect: "Verbinden",
  notAccess: "Das ist kein TRixie-Zugangscode.",
  noCamera: "Die Kamera ist nicht verfügbar. Wähle ein Bild oder füge den Link ein.",
  noQrInPicture: "In diesem Bild ist kein lesbarer QR-Code.",
  confirmTitle: "Mit „{name}“ verbinden?", confirmText: "Deine Daten liegen auf {server}.",

  search: "Code, Beschreibung oder Besitzer suchen", newItem: "Neuer Gegenstand", noItems: "Noch keine Gegenstände. Füge das Erste hinzu, das du nicht verlieren willst.",
  noMatches: "Nichts passt zu deiner Suche.", needOwner: "Lege zuerst einen Besitzer an, damit Finder wissen, wen sie erreichen.", addOwner: "Besitzer anlegen",
  code: "Code", numbering: "Nummerierung", ownCode: "Eigener Code", quantity: "Anzahl", description: "Beschreibung",
  descriptionHint: "Finder sehen diesen Text.", printed: "Etikett gedruckt", notPrinted: "Noch kein Etikett",
  deleteItem: "{name} löschen? Die Aufkleber funktionieren dann nicht mehr.", openFinder: "Ansicht für Finder zeigen",
  editItem: "Gegenstand bearbeiten",

  ownerNew: "Neuer Besitzer", ownerEdit: "Besitzer bearbeiten", name: "Name", email: "E-Mail", phone: "Telefon",
  phoneHint: "Mit Ländervorwahl, z. B. +49 170 1234567", contactBy: "Finder können nutzen",
  call: "Anruf", sms: "SMS", whatsapp: "WhatsApp", noOwners: "Noch keine Besitzer.", deleteOwner: "{name} löschen?",

  labelsNone: "Alle Gegenstände haben Etiketten.", showPrinted: "Auch Gegenstände mit Etikett zeigen", selectAll: "Alle auswählen",
  printN: "{n} Etiketten drucken", print1: "1 Etikett drucken", printing: "Druckt …", connectPrinter: "Drucker verbinden", disconnectPrinter: "Drucker trennen",
  printerReady: "Drucker verbunden", printerNone: "Kein Drucker verbunden",
  noSerial: "Dieser Browser kann nicht direkt drucken. Nutze Chrome, Edge oder Opera am Computer oder speichere die Etiketten als Bilder.",
  cut: "Vorschub und Schnitt", savePng: "Als Bild speichern",
  confirmPrint: "Sind alle Etiketten richtig herausgekommen?", confirmPrintText: "Dann werden sie als gedruckt markiert.",
  yesPrinted: "Ja, als gedruckt markieren", noPrinted: "Nein",
  tooNarrow: "Der QR-Code passt nicht auf {tape}-mm-Band. Wähle in den Einstellungen ein breiteres.",
  wrongTape: "Im Drucker ist {loaded}-mm-Band, die Etiketten sind aber für {expected} mm.",
  noTape: "Im Drucker ist kein Band.",
  printerError: "Der Drucker meldet: {errors}", printerSilent: "Der Drucker antwortet nicht. Ist er eingeschaltet?",
  "no-media": "kein Band", "tape-end": "Band zu Ende", "cutter-jam": "Schneider klemmt", "transmission-error": "Übertragungsfehler",
  "cover-open": "Deckel offen", "wrong-media": "falsches Band", "buffer-overflow": "zu viele Daten",

  workspace: "Arbeitsbereich", tape: "Bandbreite", labelText: "Text auf dem Etikett", textNone: "Nur QR-Code", textCode: "Code",
  textDescription: "Code und Beschreibung", halfCut: "Halbschnitt zwischen Etiketten, damit sie sich einzeln ablösen lassen",
  preview: "Vorschau", saved: "Gespeichert",
  prefixes: "Nummerierung", prefixesText: "Ein Präfix nummeriert neue Gegenstände automatisch, z. B. KEY-1, KEY-2.", prefix: "Präfix", next: "nächster: {code}",
  deletePrefix: "Präfix {name} löschen? Vorhandene Gegenstände behalten ihre Codes.",
  access: "Zugang", accessText: "Jedes Gerät kann einen eigenen Zugangscode haben. Lösche den Code, wenn du das Gerät verlierst.",
  newAccess: "Neuer Zugangscode", accessName: "Für welches Gerät?", thisDevice: "dieses Gerät",
  accessOnce: "Scanne ihn jetzt mit dem anderen Gerät. Er wird nicht noch einmal gezeigt. Wer ihn hat, kann diesen Arbeitsbereich verwalten.",
  copyLink: "Link kopieren", copied: "Kopiert", deleteKey: "Zugang „{name}“ löschen? Das Gerät wird ausgesperrt.",
  connections: "Verbindungen auf diesem Gerät", current: "aktiv", switch: "Wechseln", disconnect: "Entfernen", addConnection: "Mit einem weiteren verbinden",
  removeConnection: "„{name}“ von diesem Gerät entfernen? Zum erneuten Verbinden brauchst du einen Zugangscode.",
  backup: "Sicherung", backupText: "Alles außer den Zugangscodes, bereit zum Import in eine andere Installation.", download: "Sicherung herunterladen",
  language: "Sprache",

  "error.offline": "Der Server ist nicht erreichbar.", "error.unauthorized": "Dieser Zugangscode ist nicht mehr gültig.",
  "error.code_taken": "Dieser Code wird schon verwendet.", "error.owner_in_use": "Dieser Besitzer hat noch Gegenstände.",
  "error.prefix_exists": "Dieses Präfix gibt es schon.", "error.last_key": "Der letzte Zugangscode kann nicht gelöscht werden.",
  "error.busy": "Jemand anderes ändert gerade dieselben Daten. Bitte versuche es erneut.", "error.not_found": "Das gibt es nicht mehr.",
  "error.internal": "Auf dem Server ist etwas schiefgegangen.", "error.invalid": "Bitte prüfe deine Eingabe: {message}",
};

export const languages = { en: "English", de: "Deutsch" } as const;
export type Language = keyof typeof languages;
const texts: Record<Language, Record<TextKey, string>> = { en, de };

function initialLanguage(): Language {
  const stored = localStorage.getItem("trixie.language");
  if (stored === "en" || stored === "de") return stored;
  return navigator.language.toLowerCase().startsWith("de") ? "de" : "en";
}

let language = $state<Language>(initialLanguage());

export function currentLanguage(): Language {
  return language;
}

export function setLanguage(value: Language): void {
  language = value;
  localStorage.setItem("trixie.language", value);
}

export function t(key: TextKey, values: Record<string, string | number> = {}): string {
  return texts[language][key].replace(/\{(\w+)\}/g, (match, name) => String(values[name] ?? match));
}

export function hasText(key: string): key is TextKey {
  return Object.hasOwn(en, key);
}
