// German is the source: its shape is the Catalog type the other languages
// must satisfy. Swiss spelling (ss, never ß), generic masculine.
export const de = {
  title: "fyrabig",
  menu: {
    overview: "Dein Stand",
    pensions: "Vorsorge",
    taxes: "Steuern",
    deadlines: "Fristen",
    talk: "Gespräch",
    label: "Hauptmenü",
    language: "Sprache",
  },
  footer: {
    note: "Deine Angaben bleiben in dieser Installation.",
    draft:
      "Ohne Konto bleiben deine Antworten in diesem Browser; gespeichert werden sie erst mit einem Konto.",
    reset: "Neu beginnen",
    confirm: "Alle Angaben löschen und von vorne beginnen?",
    yes: "Ja, alles löschen",
    no: "Abbrechen",
  },
  status: {
    loading: "Einen Moment …",
    loadFailed: "Deine Angaben konnten nicht geladen werden.",
    saveFailed:
      "Das konnte nicht gespeichert werden. Deine bisherigen Antworten sind noch da, bitte versuche es noch einmal.",
    refused:
      "Diese Eingabe wurde nicht angenommen. Bitte prüfe sie; wenn sie stimmt, lade die Seite neu.",
    conflict:
      "Deine Angaben wurden inzwischen an einem anderen Ort geändert. Du siehst jetzt den aktuellen Stand; deine letzte Eingabe wurde nicht gespeichert.",
    dismiss: "Meldung schliessen",
    retry: "Noch einmal versuchen",
    expired: "Du bist nicht mehr angemeldet. Bitte melde dich neu an.",
    noSession:
      "Die Anmeldung hat geklappt, aber dein Browser hat sie nicht behalten. Unter dieser Adresse geht das nur über HTTPS.",
    failed: "Das hat nicht geklappt. Bitte versuche es noch einmal.",
  },
  account: {
    signIn: "Anmelden",
    signOut: "Abmelden",
    email: "E-Mail-Adresse",
    password: "Passwort",
    newPassword: "Neues Passwort",
    repeat: "Passwort wiederholen",
    current: "Bisheriges Passwort",
    code: "Wiederherstellungscode",
    passwordRule: "Mindestens 10 Zeichen.",
    register: {
      lead: "Das war die letzte Frage. Danke, {{name}}.",
      why: "Bis hierher liegen deine Antworten nur in diesem Browser. Leg jetzt ein Konto an: Dann bleiben sie gespeichert, und du kommst von jedem Gerät zu deinem Stand.",
      noMail:
        "Die Adresse ist dein Anmeldename. fyrabig schickt dir nie eine E-Mail.",
      go: "Konto anlegen",
    },
    recoveryCode: {
      title: "Dein Wiederherstellungscode",
      renewed:
        "Dein Passwort ist geändert. Der bisherige Code gilt nicht mehr, das ist der neue.",
      requested: "Der bisherige Code gilt nicht mehr, das ist der neue.",
      text: "Mit diesem Code setzt du ein neues Passwort, falls du deines vergisst. Einen anderen Weg zurück in dein Konto gibt es nicht: fyrabig verschickt keine E-Mails.",
      once: "Er wird nur dieses eine Mal angezeigt. Schreib ihn auf oder leg ihn in deinem Passwortmanager ab.",
      go: "Ich habe ihn notiert",
    },
    login: {
      title: "Anmelden",
      forgot: "Passwort vergessen?",
      fresh: "Noch kein Konto?",
      start: "Zuerst ein paar Fragen beantworten",
    },
    recover: {
      title: "Neues Passwort setzen",
      text: "Dazu brauchst du deinen Wiederherstellungscode: den letzten, den du notiert hast.",
      go: "Passwort setzen",
      back: "Zurück zur Anmeldung",
    },
    manage: {
      title: "Konto",
      as: "Du bist angemeldet als {{email}}.",
      back: "Zurück zu deinen Angaben",
      change: "Passwort ändern",
      changed:
        "Dein Passwort ist geändert. Auf anderen Geräten bist du jetzt abgemeldet.",
      code: "Wiederherstellungscode",
      codeText:
        "Hast du den Code nicht mehr, erzeugst du hier einen neuen. Der bisherige gilt danach nicht mehr.",
      codePassword: "Passwort für den neuen Code",
      codeGo: "Neuen Code erzeugen",
      everywhere: "Überall abmelden",
      everywhereText:
        "Meldet dich auf allen Geräten ab, auch auf diesem. «Abmelden» am Fuss der Seite gilt nur für diesen Browser.",
      everywhereGo: "Auf allen Geräten abmelden",
      remove: "Konto löschen",
      removeText:
        "Löscht dein Konto und alle Angaben darin. Das lässt sich nicht rückgängig machen.",
      removePassword: "Passwort zur Bestätigung",
      removeGo: "Konto und alle Angaben löschen",
    },
    err: {
      email: "Das ist keine E-Mail-Adresse.",
      short: "Das Passwort braucht mindestens 10 Zeichen.",
      long: "Das Passwort ist zu lang.",
      mismatch: "Die beiden Passwörter stimmen nicht überein.",
      invalid: "Diese Eingabe wurde nicht angenommen. Bitte prüfe sie.",
      taken: "Für diese Adresse gibt es schon ein Konto.",
      draft:
        "Deine Antworten aus dem Gespräch wurden nicht angenommen. Bitte beginne das Gespräch neu, unten auf der Seite.",
      credentials: "E-Mail-Adresse oder Passwort stimmen nicht.",
      code: "E-Mail-Adresse oder Code stimmen nicht.",
      wrong: "Das Passwort stimmt nicht.",
      throttled:
        "Zu viele Versuche. Bitte warte einen Moment und versuche es noch einmal.",
      closed: "Neue Konten können hier nicht angelegt werden.",
      failed: "Das hat nicht geklappt. Bitte versuche es noch einmal.",
    },
  },
  common: {
    next: "Weiter",
    change: "ändern",
    many: "Mehrere möglich",
    noneNext: "Nichts davon, weiter",
    shared: "Gemeinsam",
  },
  intro: {
    lead: "Willkommen bei fyrabig, dem Werkzeug für deinen Übergang in die Pensionierung.",
    why: "Bevor es etwas zu rechnen gibt, muss ich deine Situation kennen: wer plant, wann du aufhören möchtest, welche Vorsorge du hast und welche Unterlagen schon da sind. Daraus ergibt sich, welche Fragen für dich wichtig sind und was dir noch fehlt.",
    time: "Es sind ein paar kurze Fragen, das dauert etwa zwei Minuten. Du kannst jederzeit aufhören: Deine Antworten sind gespeichert, und beim nächsten Mal machen wir genau an dieser Stelle weiter.",
    before:
      "Damit du nicht mittendrin stecken bleibst, hier vorab, was du brauchst:",
    start: "Los geht’s",
    now: {
      sub: "Jetzt",
      title: "Für dieses Gespräch",
      birth: "Dein Geburtsdatum",
      partner: "Falls ihr zu zweit plant: dieselben Angaben für deinen Partner",
      canton: "Dein Wohnkanton",
      when: "Eine grobe Vorstellung, wann du aufhören möchtest",
      note: "Keine Beträge, kein Upload. «Weiss ich noch nicht» ist auch eine Antwort.",
    },
    later: {
      sub: "Später",
      title: "Für die Berechnungen",
      note: "Im Gespräch kreuzt du nur an, was du schon hast. Was fehlt, kommt auf deine Liste.",
    },
  },
  resume: {
    named: "Willkommen zurück, {{name}}. Wir waren bei «{{station}}».",
    plain: "Willkommen zurück. Wir waren bei «{{station}}».",
  },
  done: {
    text: "Das war die letzte Frage. Danke, {{name}}. Dein Stand ist bereit, und oben findest du ab jetzt das Menü.",
    go: "Deinen Stand ansehen",
  },
  progress: {
    label: "Dein Einstieg",
    fresh: "Ein paar kurze Fragen",
    freshRest: "etwa zwei Minuten",
    count: "Schritt {{n}} von {{total}}",
    rest2: "noch etwa zwei Minuten",
    rest1: "noch etwa eine Minute",
    rest0: "gleich geschafft",
    editing: "Antwort ändern",
    editingRest: "die übrigen Antworten bleiben",
    all: "Alle Fragen beantwortet",
    allRest: "Du kannst jede Antwort ändern.",
    open: "alle zeigen",
    close: "schliessen",
  },
  stations: {
    name: "Name",
    birth: "Geburtsdatum",
    household: "Haushalt",
    canton: "Wohnkanton",
    work: "Arbeit",
    when: "Zeitpunkt",
    inventory: "Vorsorge",
    docs: "Unterlagen",
    concerns: "Anliegen",
  },
  q: {
    name: {
      text: "Wie soll ich dich ansprechen?",
      placeholder: "Vorname oder Spitzname",
      ack: "Danke, {{name}}.",
    },
    birth: {
      text: "Wann bist du geboren? Daraus ergeben sich später deine Fristen.",
    },
    household: {
      text: "Planst du für dich allein oder zu zweit? Je nach Zivilstand hängen AHV, Steuern und die Absicherung des anderen zusammen.",
    },
    partnerName: { text: "Wie heisst dein Partner?", placeholder: "Vorname" },
    partnerBirth: { text: "Und wann ist {{partner}} geboren?" },
    sex: {
      text: "Welches Geschlecht steht in deinem Ausweis? Bei der AHV gelten für Frauen bis Jahrgang 1969 eigene Regeln.",
    },
    partnerSex: {
      text: "Und welches Geschlecht steht im Ausweis von {{partner}}?",
    },
    canton: {
      text: "In welchem Kanton wohnst du? Die Steuern beim Bezug unterscheiden sich von Kanton zu Kanton. Die Gemeinde fragen wir später, wenn es um die Steuern geht.",
      placeholder: "Kanton wählen",
    },
    work: {
      text: "Wie arbeitest du heute? Davon hängt ab, ob und wie du einer Pensionskasse angeschlossen bist.",
    },
    pensum: { text: "Mit welchem Pensum?" },
    work2: { text: "Und wie arbeitet {{partner}}?" },
    pensum2: { text: "Mit welchem Pensum?" },
    when: {
      text: "Wann möchtest du aufhören zu arbeiten, {{name}}? Eine grobe Vorstellung genügt, du kannst sie jederzeit ändern.",
      textIdle:
        "Wann möchtest du deine AHV-Rente beziehen, {{name}}? Eine grobe Vorstellung genügt, du kannst sie jederzeit ändern.",
    },
    when2: {
      text: "Und {{partner}}?",
      textIdle: "Und {{partner}}: Wann soll die AHV-Rente beginnen?",
      textWork: "Und {{partner}}: Wann soll die Erwerbsarbeit enden?",
    },
    inventory: {
      text: "Welche Vorsorge und welches Vermögen hast du? Nur ankreuzen, Beträge kommen später.",
      textPair:
        "Welche Vorsorge und welches Vermögen habt ihr? Vorsorge gehört immer einer Person, darum frage ich für euch beide einzeln. Nur ankreuzen, Beträge kommen später.",
      none: "Nichts davon",
    },
    docs: {
      text: "Welche Unterlagen hast du schon zur Hand? Was fehlt, kommt auf deine Liste, hochladen musst du jetzt nichts.",
      textPair:
        "Welche Unterlagen habt ihr schon zur Hand? Was fehlt, kommt auf deine Liste, hochladen musst du jetzt nichts.",
      none: "Noch keine",
    },
    concerns: {
      text: "Zum Schluss: Was beschäftigt dich am meisten? Damit beginnen wir.",
      none: "Nichts Bestimmtes",
    },
  },
  date: {
    day: "Tag",
    month: "Monat",
    year: "Jahr",
    dd: "TT",
    mm: "MM",
    yyyy: "JJJJ",
    invalid: "Bitte als Tag, Monat und Jahr eingeben, zum Beispiel 12 03 1968.",
  },
  opt: {
    sex: { female: "Frau", male: "Mann" },
    household: {
      single: "Allein",
      married: "Zu zweit, verheiratet",
      registered: "Zu zweit, eingetragene Partnerschaft",
      unmarried: "Zu zweit, unverheiratet",
    },
    work: {
      employed: "Angestellt",
      self_employed: "Selbständig",
      both: "Beides",
      none: "Zurzeit nicht erwerbstätig",
    },
    pensum: {
      "100": "100 %",
      "80-90": "80 bis 90 %",
      "50-70": "50 bis 70 %",
      "under-50": "Weniger als 50 %",
    },
    when: {
      early: "Vor dem Referenzalter",
      regular: "Zum Referenzalter",
      later: "Später",
      gradual: "Schrittweise, mit reduziertem Pensum",
      unknown: "Weiss ich noch nicht",
    },
    inventory: {
      pk: "Pensionskasse",
      fz: "Freizügigkeitskonto",
      "3a": "Säule 3a",
      life: "Lebensversicherung",
      home: "Wohneigentum",
      savings: "Erspartes und Wertschriften",
    },
    docs: {
      pk_statement: "Vorsorgeausweis der Pensionskasse",
      pk_rules: "Reglement der Pensionskasse",
      ahv_account: "Auszug aus dem individuellen AHV-Konto",
      ahv_forecast: "AHV-Rentenvorausberechnung",
      "3a_statements": "Auszüge der Säule-3a-Konten",
      tax_return: "Letzte Steuererklärung",
    },
    docHints: {
      pk_statement:
        "Kommt jedes Jahr von deiner Pensionskasse, oft auch im Online-Portal.",
      pk_rules: "Bei deiner Pensionskasse oder beim Arbeitgeber erhältlich.",
      ahv_account: "Bestellst du bei der Ausgleichskasse.",
      ahv_forecast: "Bestellst du bei der Ausgleichskasse.",
      "3a_statements": "Bei deiner Bank oder Versicherung.",
      tax_return: "In deinen Steuerunterlagen.",
    },
    concerns: {
      enough: "Reicht das Geld?",
      form: "Rente oder Kapital?",
      early: "Kann ich früher aufhören?",
      taxes: "Steuern beim Bezug",
      partner: "Ist mein Partner abgesichert?",
      deadlines: "Welche Fristen muss ich einhalten?",
    },
    canton: {
      AG: "Aargau",
      AI: "Appenzell Innerrhoden",
      AR: "Appenzell Ausserrhoden",
      BE: "Bern",
      BL: "Basel-Landschaft",
      BS: "Basel-Stadt",
      FR: "Freiburg",
      GE: "Genf",
      GL: "Glarus",
      GR: "Graubünden",
      JU: "Jura",
      LU: "Luzern",
      NE: "Neuenburg",
      NW: "Nidwalden",
      OW: "Obwalden",
      SG: "St. Gallen",
      SH: "Schaffhausen",
      SO: "Solothurn",
      SZ: "Schwyz",
      TG: "Thurgau",
      TI: "Tessin",
      UR: "Uri",
      VD: "Waadt",
      VS: "Wallis",
      ZG: "Zug",
      ZH: "Zürich",
    },
  },
  short: {
    single: "allein",
    paired: "zu zweit",
    pairedWith: "zu zweit, mit {{partner}}",
    pension: "{{answer}} (AHV-Rente)",
    ticked: "{{n}} angekreuzt",
    docs: "{{n}} von {{total}} vorhanden",
    topics_one: "{{count}} Thema",
    topics_other: "{{count}} Themen",
  },
  overview: {
    kicker: "Dein Stand",
    title: "Das wissen wir, {{name}}.",
    complete:
      "Deine Situation ist erfasst und alle Unterlagen sind da. Als Nächstes erfassen wir die Zahlen daraus.",
    missing_one:
      "Deine Situation ist erfasst. Für die Berechnungen fehlt noch eine Unterlage. Du kannst sie in Ruhe besorgen, hier geht nichts verloren.",
    missing_other:
      "Deine Situation ist erfasst. Für die Berechnungen fehlen noch {{count}} Unterlagen. Du kannst sie in Ruhe besorgen, hier geht nichts verloren.",
    answers: "Deine Angaben",
    docs: "Deine Unterlagen",
    present: "Vorhanden",
    absent: "Fehlt noch.",
    concerns: "Was dich beschäftigt",
    topics: "Mögliche Themen",
    need: "Dafür brauchen wir noch:",
    ready: "Alle Unterlagen dafür sind da.",
    compare: "Zum Vergleich",
  },
  pension: {
    kicker: "Vorsorge",
    title: "Rente oder Kapital?",
    intro:
      "Die Pensionskasse zahlt das Altersguthaben als Rente, als Kapital oder gemischt aus. Hier stehen die drei Wege nebeneinander, mit den Zahlen deines Vorsorgeausweises. Alle Beträge sind vor Steuern.",
    figures: "Zahlen vom Vorsorgeausweis",
    figuresHint:
      "Der Ausweis nennt die voraussichtlichen Leistungen für ein bestimmtes Alter. Nimm die drei Zahlen, die zum selben Alter gehören.",
    age: "Alter, für das die Zahlen gelten",
    capital: "Voraussichtliches Altersguthaben, in Franken",
    yearly: "Voraussichtliche Altersrente pro Jahr, in Franken",
    rate: "Umwandlungssatz nach diesen Zahlen: {{rate}}",
    invalid: {
      age: "Ein Alter zwischen {{min}} und {{max}}.",
      amount:
        "Ein Betrag in ganzen Franken. Die Rente pro Jahr kann nicht höher sein als das Guthaben.",
      ret: "Eine Rendite zwischen 0 und 10 Prozent.",
    },
    assumptions: "Deine Annahmen",
    share: "Kapitalanteil beim gemischten Weg",
    shareValue: "{{share}} % Kapital",
    ret: "Rendite auf dem bezogenen Kapital, in Prozent pro Jahr",
    retHint:
      "Was du mit dem bezogenen Kapital nach Kosten pro Jahr zu verdienen annimmst. Mit 0 bleibt es, wie es ist.",
    variants: "Die drei Wege",
    empty:
      "Sobald Alter, Guthaben und Rente erfasst sind, steht hier der Vergleich.",
    failed: "Der Vergleich konnte nicht geladen werden.",
    allPension: "Alles als Rente",
    mix: "Gemischt, {{share}} % Kapital",
    allCapital: "Alles als Kapital",
    perYear: "Rente pro Jahr",
    once: "Kapital einmalig",
    lasts: "Kapital reicht bis und mit Alter",
    forever: "unbegrenzt",
    none: "–",
    household: "Haushalt zusammen",
    method:
      "«Kapital reicht bis» heisst: Dem Kapital wird jedes Jahr so viel entnommen, wie dafür an Rente wegfällt, und der Rest wirft die angenommene Rendite ab. Teuerung und Steuern sind nicht berücksichtigt.",
    notes: "Gut zu wissen",
    // BVG Art. 37 Abs. 2 and 4, Art. 37a Abs. 1, consolidated version of
    // 2025-01-01 (fedlex.admin.ch/eli/cc/1983/797_797_797/de), read 2026-12.
    noteQuarter:
      "Das Gesetz gibt dir das Recht, einen Viertel des Altersguthabens, das deine Altersleistung nach BVG bestimmt, als Kapital zu beziehen. Ob mehr möglich ist, steht im Reglement deiner Pensionskasse.",
    noteDeadline:
      "Das Reglement kann eine Frist vorsehen, bis wann der Kapitalbezug angemeldet sein muss.",
    noteConsent:
      "Wer verheiratet ist oder in eingetragener Partnerschaft lebt, braucht für die Auszahlung als Kapital die schriftliche Zustimmung des Partners.",
    source: "Quelle: BVG Art. 37 und 37a, Stand 1. Januar 2025.",
  },
  tabs: { ahv: "AHV", pension: "Pensionskasse" },
  // The rules behind these texts and where they were read: see
  // backend/internal/ahv. The notes: partial pension while drawn early AHVG
  // Art. 40 para. 4 and leaflet 3.04 no. 4 and 5; contributions no. 8;
  // declaring a deferral AHVV Art. 55quater para. 1; lower rates for low
  // incomes AHVG Art. 40a para. 3; splitting leaflet 3.01 no. 18; ceiling
  // with incomplete contribution periods AHVV Art. 53bis; supplement for the
  // transitional generation AHVG Art. 34bis para. 4; review of the rates
  // AHVG Art. 39 para. 4 and 40a para. 2. Read 2026-12.
  ahv: {
    kicker: "Vorsorge",
    title: "AHV: früher oder später?",
    intro:
      "Die Altersrente der AHV beginnt zum Referenzalter. Du kannst sie bis zu zwei Jahre früher beziehen, dann fällt sie tiefer aus, oder ein bis fünf Jahre aufschieben, dann fällt sie höher aus. Hier stehen die drei Zeitpunkte nebeneinander. Alle Beträge sind vor Steuern.",
    figures: "Zahl aus der Rentenvorausberechnung",
    figuresHint:
      "Die Ausgleichskasse rechnet dir auf Anfrage aus, wie hoch deine Altersrente zum Referenzalter voraussichtlich ist. Trag die Monatsrente so ein, wie sie dort steht.",
    pension: "Altersrente pro Monat zum Referenzalter, in Franken",
    early: "«Früher» heisst: so viele Monate vor dem Referenzalter",
    late: "«Später» heisst: so viele Monate nach dem Referenzalter",
    reference: "Referenzalter: {{age}}. Die Rente beginnt im {{from}}.",
    invalid: {
      pension: "Ein Betrag pro Monat in ganzen Franken, höchstens {{max}}.",
      months: "Eine Zahl zwischen {{min}} und {{max}}.",
    },
    transition:
      "Frauen der Jahrgänge 1961 bis 1969 haben beim Vorbezug eigene Kürzungssätze und ohne Vorbezug einen Rentenzuschlag. Beides hängt vom Einkommen ab und wird hier noch nicht gerechnet: Du siehst nur die Rente zum Referenzalter.",
    former:
      "Für Frauen bis Jahrgang 1960 gilt das Referenzalter 64 des früheren Rechts. Früher oder später beziehen wird dafür nicht gerechnet.",
    variants: "Die drei Zeitpunkte",
    empty:
      "Sobald die Monatsrente erfasst ist, stehen hier die Zeitpunkte nebeneinander.",
    failed: "Die Berechnung konnte nicht geladen werden.",
    kind: {
      early: "Früher",
      reference: "Zum Referenzalter",
      late: "Später",
    },
    from: "Rente ab",
    atAge: "Alter {{age}}",
    age: "{{years}}",
    ageMonths_one: "{{years}} Jahre und {{count}} Monat",
    ageMonths_other: "{{years}} Jahre und {{count}} Monate",
    reduction: "Kürzung",
    supplement: "Zuschlag",
    monthly: "Rente pro Monat",
    yearly: "Rente pro Jahr, mit 13. Rente",
    even: "Aufholpunkt",
    use: "Für die Summe nehmen",
    used: "Für die Summe gewählt",
    method:
      "Aufholpunkt: das Alter, ab dem der spätere Bezug insgesamt mehr ausbezahlt hat als der frühere. Verglichen wird jeweils mit dem Bezug zum Referenzalter. Gezählt sind die Monatsrenten, ohne Teuerung, Zins und Steuern.",
    sum: "Zusammengezählt",
    sumEmpty:
      "Sobald für alle die Monatsrente erfasst ist, steht hier die Summe.",
    sumHint: "Mit dem Zeitpunkt, den du oben gewählt hast.",
    sumHintPair:
      "Mit dem Zeitpunkt, den ihr oben für jeden gewählt habt. Die Tabelle zeigt, ab wann sich etwas ändert.",
    together: "Zusammen pro Monat",
    capped:
      "Die beiden Renten eines Ehepaars betragen zusammen höchstens {{ceiling}} pro Monat (Plafonierung, Stand {{year}}). Sobald beide das Referenzalter erreicht haben oder vorbeziehen, werden beide anteilig gekürzt, auch wenn einer seine Rente aufschiebt. Der Zuschlag für den Aufschub kommt danach dazu, die Kürzung für den Vorbezug geht danach ab.",
    uncapped:
      "Eure beiden Renten liegen zusammen unter der Grenze von {{ceiling}} pro Monat, ab der die Renten eines Ehepaars gekürzt werden (Plafonierung, Stand {{year}}).",
    sumAhv: "AHV pro Jahr, mit 13. Rente",
    sumFund: "Pensionskasse pro Jahr, gemischter Weg",
    sumTotal: "Zusammen pro Jahr",
    fundMissing:
      "Die Rente der Pensionskasse kommt dazu, sobald die Zahlen unter «Pensionskasse» erfasst sind.",
    notes: "Gut zu wissen",
    noteEarly:
      "Die vorbezogene Rente ist bis zum Referenzalter meist etwas tiefer als hier gezeigt: Weil noch Beitragsjahre fehlen, zahlt die AHV in dieser Zeit eine Teilrente. Zum Referenzalter wird die Rente neu berechnet. Verlange für den Vorbezug eine eigene Vorausberechnung.",
    noteContrib:
      "Wer die Rente vorbezieht, zahlt bis zum Referenzalter weiter AHV-Beiträge.",
    noteDefer:
      "Den Aufschub musst du spätestens ein Jahr nach dem Referenzalter anmelden. Danach kannst du die Rente auf jeden Monat abrufen; eine feste Dauer legst du nicht im Voraus fest.",
    noteLow:
      "Für tiefe durchschnittliche Einkommen sieht das Gesetz tiefere Kürzungssätze beim Vorbezug vor. Das ist hier nicht berücksichtigt.",
    noteCouple:
      "Sobald beide Ehepartner das Referenzalter erreicht haben, teilt die AHV die Einkommen der Ehejahre hälftig auf und berechnet beide Renten neu. Nimm darum die Beträge, die die Vorausberechnung für diese Zeit nennt. Bei unvollständiger Beitragsdauer liegt die Plafonierungsgrenze tiefer; das ist hier nicht berücksichtigt.",
    noteTransition:
      "Der Rentenzuschlag für Frauen der Jahrgänge 1961 bis 1969 kommt zur Rente dazu und wird nicht plafoniert. Er ist in den Zahlen hier nicht enthalten.",
    noteRates:
      "Kürzungs- und Zuschlagssätze sind die heute gültigen. Der Bundesrat überprüft sie mindestens alle zehn Jahre und kann sie neu festlegen: Wer erst in einigen Jahren bezieht, für den können andere Sätze gelten.",
    aboveMaximum:
      "Das liegt über der höchsten Altersrente von {{max}} pro Monat (Stand {{year}}). Gemeint ist die Rente einer Person, ohne Zuschlag für einen Aufschub.",
    source:
      "Quellen: AHVG Art. 21, 34, 34ter, 35, 39, 40 und 40a, AHVV Art. 55ter und 56bis, Merkblätter 3.01 und 3.04 der AHV/IV. Beträge Stand {{year}}.",
  },
  // The rules behind these texts and where they were read: see
  // backend/internal/tax.
  taxes: {
    kicker: "Steuern",
    title: "Was kostet der Kapitalbezug?",
    intro:
      "Wer Guthaben aus Pensionskasse, Freizügigkeit oder Säule 3a als Kapital bezieht, zahlt darauf einmal Steuern: an Bund, Kanton, Gemeinde und Kirche, getrennt vom übrigen Einkommen. Was im selben Jahr ausbezahlt wird, zählt zusammen. Hier steht dein Plan neben dem Bezug von allem im selben Jahr.",
    introOnly:
      "Wer Guthaben aus Pensionskasse, Freizügigkeit oder Säule 3a als Kapital bezieht, zahlt darauf einmal Steuern: an Bund, Kanton und Gemeinde, getrennt vom übrigen Einkommen. Was im selben Jahr ausbezahlt wird, zählt zusammen. Hier steht dein Plan neben dem Bezug von allem im selben Jahr.",
    where: "Wohnort und Konfession",
    whereHint:
      "Du wohnst im Kanton {{canton}}. Die Gemeinde bestimmt den Steuerfuss, die Konfession die Kirchensteuer.",
    whereOnly: "Wohnort",
    whereOnlyHint:
      "Du wohnst im Kanton {{canton}}. Die Gemeinde bestimmt den Steuerfuss. Eine Kirchensteuer gibt es in diesem Kanton nicht.",
    municipality: "Wohngemeinde",
    confession: "Konfession",
    confessionOf: "Konfession von {{name}}",
    children: "Kinder im Haushalt",
    childrenOf: "Kinder im Haushalt von {{name}}",
    childrenHint:
      "Kinder im Haushalt bestimmen den Tarif, wenn du allein besteuert wirst. Es zählt das Jahr des Bezugs, nicht heute.",
    childrenBoth:
      "Für gemeinsame Kinder gilt der günstigere Tarif nur für einen von euch.",
    childrenNo: "Nein",
    childrenYes: "Ja, trägt den Unterhalt zur Hauptsache",
    noteParent:
      "Wer allein besteuert wird, mit Kindern im gleichen Haushalt lebt und ihren Unterhalt zur Hauptsache bestreitet, zahlt nach dem Tarif der Verheirateten. Das gilt pro Kind nur für einen Elternteil.",
    noteParentSpousesOnly:
      "Wer allein besteuert wird, mit Kindern im gleichen Haushalt lebt und ihren Unterhalt zur Hauptsache bestreitet, zahlt beim Bund nach dem Tarif der Verheirateten. Der Kanton {{canton}} sieht das für Kapitalbezüge nicht vor.",
    noteParentOneRate:
      "Wer allein besteuert wird, mit Kindern im gleichen Haushalt lebt und ihren Unterhalt zur Hauptsache bestreitet, zahlt beim Bund nach dem Tarif der Verheirateten. Der Kanton {{canton}} besteuert Kapitalbezüge für alle zum gleichen Satz.",
    noteAge:
      "Das Tessin rechnet einen Kapitalbezug nach Alter und Geschlecht in eine Rente um und besteuert ihn zum Satz dieser Rente, mindestens 2 und höchstens 3 Prozent. Als Alter gilt das Jahr der Auszahlung minus das Geburtsjahr.",
    noteThurgau:
      "Im Thurgau decken sich Schul- und Kirchgemeinden nicht mit den politischen Gemeinden. Gerechnet ist mit dem Gesamtsteuerfuss, den der Kanton für die Gemeinde ausweist: dem der einwohnerstärksten Ortsteile. Je nach Ortsteil weicht die Steuer davon ab.",
    choose: "Bitte wählen",
    confessions: {
      reformed: "Evangelisch-reformiert",
      catholic: "Römisch-katholisch",
      christ_catholic: "Christkatholisch",
      none: "Andere oder keine",
    },
    assets: "Guthaben und Bezugsjahr",
    assetsHint:
      "Erfasse jedes Guthaben einzeln, das du als Kapital beziehen willst, mit dem Jahr der Auszahlung. Verschiebe die Jahre und sieh, was sich ändert.",
    asset: "Guthaben {{n}}",
    kind: "Art",
    kinds: {
      pk: "Pensionskasse",
      fz: "Freizügigkeit",
      "3a": "Säule 3a",
    },
    label: "Bezeichnung (freiwillig)",
    amount: "Betrag, in Franken",
    year: "Jahr der Auszahlung",
    invalidYear: "Bitte ein Jahr zwischen {{min}} und {{max}} angeben.",
    add: "Guthaben hinzufügen",
    remove: "Entfernen",
    takeOver: "Kapital aus «Rente oder Kapital» übernehmen: {{amount}}",
    compare: "Die zwei Wege nebeneinander",
    plan: "Dein Plan",
    together: "Alles im selben Jahr",
    sum: "Alle Jahre zusammen",
    drawn: "Bezug",
    federal: "Bund",
    canton: "Kanton",
    municipal: "Gemeinde",
    church: "Kirche",
    total: "Steuern",
    open: "noch offen",
    same: "Dein Plan zieht alles im selben Jahr: Es gibt keinen Unterschied.",
    equal:
      "Dein Plan kostet gleich viel Steuern wie der Bezug von allem im selben Jahr.",
    noDirectory: "Die Gemeinden konnten nicht geladen werden.",
    less: "Dein Plan kostet {{amount}} weniger Steuern als der Bezug von allem im selben Jahr.",
    more: "Dein Plan kostet {{amount}} mehr Steuern als der Bezug von allem im selben Jahr.",
    empty:
      "Sobald ein Guthaben einen Betrag und ein Jahr hat, stehen hier die Steuern.",
    failed: "Die Steuern konnten nicht berechnet werden.",
    noCanton:
      "Für den Kanton {{canton}} ist der Tarif noch nicht hinterlegt. Gerechnet ist erst die Bundessteuer; Kanton, Gemeinde und Kirche kommen dazu und sind meist der grössere Teil.",
    noMunicipality:
      "Ohne Wohngemeinde fehlen die Steuern von Gemeinde und Kirche in den Summen.",
    noCommune: "Ohne Wohngemeinde fehlt die Gemeindesteuer in den Summen.",
    noConfession:
      "Solange eine Konfession fehlt, ist die Kirchensteuer in den Summen nicht vollständig.",
    unrecorded:
      "Wie die Kirche der gewählten Konfession einen Kapitalbezug besteuert, ist hier noch nicht hinterlegt. Die Kirchensteuer fehlt in den Summen.",
    needsBirth:
      "Das Tessin rechnet einen Kapitalbezug nach Alter und Geschlecht in eine Rente um. Ohne Geburtsdatum und Geschlecht aus dem Gespräch ist erst die Bundessteuer gerechnet.",
    notes: "Gut zu wissen",
    noteYear:
      "Alle Kapitalbezüge desselben Jahres werden zusammengezählt und gemeinsam besteuert. Je höher die Summe, desto höher der Satz.",
    noteYearJoint:
      "Alle Kapitalbezüge desselben Jahres werden zusammengezählt und gemeinsam besteuert, bei Ehepaaren und eingetragenen Partnern die von beiden. Je höher die Summe, desto höher der Satz.",
    noteYearApart:
      "Alle Kapitalbezüge desselben Jahres werden zusammengezählt und gemeinsam besteuert. Beim Bund zählen bei Ehepaaren und eingetragenen Partnern die von beiden zusammen, der Kanton {{canton}} besteuert die Bezüge jeder Person für sich. Je höher die Summe, desto höher der Satz.",
    noteToday:
      "Gerechnet ist mit den Tarifen und Steuerfüssen von heute, auch für künftige Jahre. Beides ändert sich von Jahr zu Jahr.",
    noteVaries:
      "In deiner Gemeinde gelten je nach Ortsteil verschiedene Steuerfüsse. Gerechnet ist mit dem ersten, den die amtliche Liste nennt.",
    noteFractions:
      "In deiner Gemeinde erheben die Fraktionen eine eigene Steuer. Gerechnet ist mit dem Satz, den die amtliche Liste für die Gemeinde nennt; je nach Fraktion weicht die Steuer davon ab.",
    noteEstimate:
      "Das ist eine Schätzung. Verbindlich rechnet das Steueramt; ob ein Bezug in mehreren Teilen möglich ist, regelt deine Vorsorgeeinrichtung.",
    source: "Quellen: DBG Art. 36 und 38, Tarif {{year}}.",
    sourceCanton: {
      AG: "Steuergesetz des Kantons Aargau §§ 43 und 45, Tarif {{year}}.",
      AR: "Steuergesetz des Kantons Appenzell Ausserrhoden Art. 41, Tarif {{year}}.",
      BE: "Steuergesetz des Kantons Bern Art. 44, Tarif {{year}}.",
      BL: "Steuergesetz des Kantons Basel-Landschaft § 36, Tarif {{year}}.",
      BS: "Steuergesetz des Kantons Basel-Stadt §§ 39 und 228, Tarif {{year}}.",
      GE: "Gesetz über die Besteuerung der natürlichen Personen des Kantons Genf (LIPP) Art. 41 und 45, Tarif {{year}}.",
      FR: "Gesetz über die direkten Kantonssteuern des Kantons Freiburg (DStG) Art. 39, Tarif {{year}}.",
      GL: "Steuergesetz des Kantons Glarus Art. 36, Stand {{year}}.",
      GR: "Steuergesetz für den Kanton Graubünden Art. 39 und 40a, Tarif {{year}}; teuerungsbereinigte Beträge nach dem Kantonsblatt der Eidgenössischen Steuerverwaltung.",
      JU: "Steuergesetz des Kantons Jura (LI) Art. 37, Tarif {{year}}.",
      LU: "Steuergesetz des Kantons Luzern §§ 58 und 259f, Tarif {{year}}.",
      NE: "Gesetz über die direkten Steuern des Kantons Neuenburg (LCdir) Art. 40bquater und 42, Tarif {{year}}.",
      NW: "Steuergesetz des Kantons Nidwalden Art. 40 und 42, Tarif {{year}}.",
      OW: "Steuergesetz des Kantons Obwalden Art. 38 und 40, Stand {{year}}.",
      SG: "Steuergesetz des Kantons St. Gallen Art. 52, Stand {{year}}.",
      SH: "Gesetz über die direkten Steuern des Kantons Schaffhausen Art. 38 und 40, Tarif {{year}}.",
      SO: "Steuergesetz des Kantons Solothurn §§ 44 und 47, Tarif {{year}}.",
      TG: "Steuergesetz des Kantons Thurgau § 39, Stand {{year}}.",
      TI: "Steuergesetz des Kantons Tessin (LT) Art. 35 und 38, Tarif {{year}}; Umrechnung in eine Rente nach der Tabelle der ESTV (Kreisschreiben 3/2009 der Tessiner Steuerverwaltung).",
      UR: "Gesetz über die direkten Steuern im Kanton Uri Art. 45, Stand {{year}}.",
      VD: "Gesetz über die direkten Kantonssteuern des Kantons Waadt (LI) Art. 47 und 49, Tarif {{year}}.",
      ZH: "Steuergesetz des Kantons Zürich §§ 35 und 37, Tarif {{year}}.",
    },
    sourceMultipliers: {
      AG: "Steuerfüsse {{year}}: Kantonales Steueramt Aargau.",
      AR: "Steuerfüsse {{year}}: Steuerverwaltung des Kantons Appenzell Ausserrhoden.",
      BE: "Steueranlagen {{year}}: Steuerverwaltung des Kantons Bern.",
      BL: "Steuerfüsse {{year}}: Statistisches Amt des Kantons Basel-Landschaft.",
      BS: "Steuerfüsse {{year}} von Riehen und Bettingen: Steuerverwaltung Basel-Stadt. Die Stadt Basel erhebt keine Gemeindesteuer.",
      GE: "Gemeindezuschläge {{year}}: Kanton Genf, Service des affaires communales.",
      FR: "Gemeindesteuerfüsse {{year}}: Kanton Freiburg, Amt für Gemeinden; Steuerfüsse der Pfarreien: Open Data des Kantons Freiburg.",
      GL: "Gemeinde- und Kirchensteuern {{year}}: Steuerverwaltung des Kantons Glarus.",
      GR: "Gemeindesteuerfüsse {{year}}: Steuerverwaltung des Kantons Graubünden.",
      JU: "Steueranlagen {{year}} der Gemeinden und Kirchensteuersätze: Kanton Jura, Service des contributions.",
      LU: "Steuereinheiten {{year}}: Dienststelle Steuern des Kantons Luzern.",
      NE: "Gemeindekoeffizienten {{year}}: Kanton Neuenburg, Service des contributions.",
      NW: "Steuerfüsse {{year}}, Rabatte abgezogen: Kantonales Steueramt Nidwalden.",
      OW: "Steuerfüsse {{year}}: Steuerverwaltung des Kantons Obwalden.",
      SG: "Steuerfüsse {{year}}: Kantonales Steueramt St. Gallen.",
      SH: "Steuerfüsse {{year}}: Steuerverwaltung des Kantons Schaffhausen.",
      SO: "Steuerfüsse {{year}}: Amt für Gemeinden des Kantons Solothurn; Dornach nach Beschluss des Regierungsrats vom 30. Juni 2026.",
      TG: "Gesamtsteuerfüsse {{year}}: Amt für Daten und Statistik des Kantons Thurgau.",
      TI: "Gemeindesteuerfüsse {{year}}: Kanton Tessin, Divisione delle contribuzioni.",
      UR: "Steuerfüsse {{year}}: Amt für Steuern des Kantons Uri.",
      VD: "Gemeindesteuerfüsse {{year}}: Statistique Vaud.",
      ZH: "Steuerfüsse {{year}}: Statistisches Amt des Kantons Zürich.",
    },
    sourceDirectory:
      "Gemeinden: Amtliches Gemeindeverzeichnis des Bundesamts für Statistik, Stand {{date}}.",
  },
  // The rules behind these texts and where they were read: see
  // backend/internal/deadlines. Read 2026-12.
  deadlines: {
    kicker: "Fristen",
    title: "Was bis wann zu tun ist",
    intro:
      "Auf dem Weg in die Pensionierung gibt es Termine, die sich nicht nachholen lassen. Hier stehen sie für dich, gerechnet aus dem Geburtsdatum und dem Zeitpunkt, den du für die AHV-Rente gewählt hast. Was nur das Reglement deiner Pensionskasse festlegt, steht ohne Datum da.",
    dates: "Deine Termine",
    datesOf: "Termine von {{name}}",
    draw: {
      early: "Gerechnet mit der AHV-Rente früher als zum Referenzalter.",
      reference: "Gerechnet mit der AHV-Rente zum Referenzalter.",
      late: "Gerechnet mit der AHV-Rente später als zum Referenzalter.",
    },
    change: "Zeitpunkt auf der Seite AHV ändern",
    fixed:
      "Früher oder später beziehen wird für diesen Jahrgang nicht gerechnet, siehe Seite AHV.",
    span: "{{from}} bis {{until}}",
    state: {
      over: "vorbei",
      since: "seither möglich",
      reached: "erreicht",
    },
    open: "Ohne Datum",
    unknown:
      "Dafür braucht es das Geburtsdatum und das Geschlecht aus dem Gespräch.",
    failed: "Die Fristen konnten nicht geladen werden.",
    item: {
      ahv_earliest: {
        title: "AHV: Vorbezug frühestens ab diesem Monat",
        text: "Die Altersrente lässt sich ab dem vollendeten 63. Altersjahr vorbeziehen, auf den Beginn jedes Monats.",
        source: "AHVG Art. 40",
      },
      ahv_register: {
        title: "AHV-Rente anmelden",
        text: "Reiche die Anmeldung (Formular 318.370) bei der Ausgleichskasse ein: etwa drei bis vier Monate, bevor du das Referenzalter erreichst, beim Vorbezug vor dem gewünschten Rentenbeginn. Sie braucht Zeit, um die Unterlagen zu beschaffen und die Rente zu berechnen.",
        source: "Merkblatt 3.01 Ziff. 8, Merkblatt 3.04 Ziff. 6",
      },
      ahv_apply: {
        title: "AHV-Vorbezug: letzter Tag für die Anmeldung",
        text: "Die Anmeldung muss spätestens am letzten Tag dieses Monats eingereicht sein, und das musst du nachweisen können. Sonst beginnt die Rente einen Monat später. Rückwirkend lässt sich der Vorbezug nicht anmelden.",
        source: "Merkblatt 3.04 Ziff. 6",
      },
      ahv_start: {
        title: "AHV-Rente beginnt, wie gewählt",
        text: "Der erste Monat mit Rente nach dem Zeitpunkt, den du auf der Seite AHV gewählt hast.",
        source: "AHVG Art. 39 und 40",
      },
      ahv_contributions: {
        title: "AHV-Beiträge ohne Erwerb bis Ende dieses Monats",
        text: "Wer vor dem Referenzalter aufhört zu arbeiten, zahlt allenfalls Beiträge als Nichterwerbstätiger, bis zum Ende des Monats, in dem er das Referenzalter erreicht. Das gilt auch mit vorbezogener Rente.",
        source: "AHVG Art. 3, Merkblatt 3.04 Ziff. 8",
      },
      ahv_reference: {
        title: "AHV-Rente zum Referenzalter ab diesem Monat",
        text: "Der Anspruch auf die Rente ohne Kürzung und Zuschlag entsteht am ersten Tag des Monats, der auf das Erreichen des Referenzalters folgt.",
        source: "AHVG Art. 21",
      },
      ahv_defer: {
        title: "AHV-Aufschub spätestens jetzt erklären",
        text: "Wer die Rente aufschieben will, muss das spätestens ein Jahr nach Erreichen des Referenzalters geltend machen: im Anmeldeformular 318.370 ankreuzen. Danach wird die Rente ohne Zuschlag festgesetzt.",
        source: "AHVV Art. 55quater, Merkblatt 3.04 Ziff. 18 und 19",
      },
      ahv_call: {
        title: "Aufgeschobene AHV-Rente abrufen",
        text: "Die aufgeschobene Rente wird frühestens ab dem Monat ausbezahlt, der auf den Abruf folgt (Formular 318.386). Für den gewählten Beginn muss der Abruf spätestens in diesem Monat bei der Ausgleichskasse sein.",
        source: "Merkblatt 3.04 Ziff. 21",
      },
      ahv_latest: {
        title: "AHV-Aufschub endet spätestens",
        text: "Länger als fünf Jahre lässt sich die Rente nicht aufschieben. Auch dann musst du sie schriftlich abrufen.",
        source: "AHVG Art. 39, Merkblatt 3.04 Ziff. 22",
      },
      fund_earliest: {
        title:
          "Pensionskasse: frühester Altersrücktritt, den ein Reglement vorsehen darf",
        text: "Kein Reglement darf den Altersrücktritt vor dem vollendeten 58. Altersjahr vorsehen. Ab dem vollendeten 63. Altersjahr steht der Vorbezug im Gesetz; ob es bei deiner Kasse früher geht, sagt ihr Reglement.",
        source: "BVV 2 Art. 1i, BVG Art. 13",
      },
      fund_latest: {
        title: "Pensionskasse: Aufschub endet spätestens",
        text: "Die Altersleistung lässt sich nur aufschieben, solange du erwerbstätig bist, und höchstens bis zum vollendeten 70. Altersjahr.",
        source: "BVG Art. 13 und 13b",
      },
      "3a_earliest": {
        title: "Säule 3a: Bezug frühestens ab diesem Monat",
        text: "Das Guthaben darf frühestens fünf Jahre vor Erreichen des Referenzalters ausbezahlt werden. Davor nur in besonderen Fällen, etwa für selbst bewohntes Wohneigentum.",
        source: "BVV 3 Art. 3",
      },
      "3a_due": {
        title: "Säule 3a wird fällig",
        text: "Bei Erreichen des Referenzalters wird das Guthaben fällig, ausser du weist nach, dass du weiter erwerbstätig bist.",
        source: "BVV 3 Art. 3",
      },
      "3a_latest": {
        title: "Säule 3a: Aufschub endet spätestens",
        text: "Wer weiter erwerbstätig ist, kann den Bezug höchstens fünf Jahre über das Referenzalter hinaus aufschieben.",
        source: "BVV 3 Art. 3",
      },
      fz_earliest: {
        title: "Freizügigkeit: Bezug frühestens ab diesem Monat",
        text: "Das Guthaben auf einem Freizügigkeitskonto oder in einer Freizügigkeitspolice darf frühestens fünf Jahre vor Erreichen des Referenzalters ausbezahlt werden.",
        source: "FZV Art. 16",
      },
      fz_due: {
        title: "Freizügigkeit wird fällig",
        text: "Bei Erreichen des Referenzalters wird das Guthaben fällig, ausser du weist nach, dass du weiter erwerbstätig bist.",
        source: "FZV Art. 16",
      },
      fz_latest: {
        title: "Freizügigkeit: Aufschub endet spätestens",
        text: "Wer weiter erwerbstätig ist, kann den Bezug höchstens fünf Jahre über das Referenzalter hinaus aufschieben.",
        source: "FZV Art. 16",
      },
      ahv_forecast: {
        title: "Rentenvorausberechnung bestellen",
        text: "Sie fehlt noch bei den Unterlagen. Die Ausgleichskasse rechnet sie auf Anfrage aus; ohne sie fehlt die Zahl für die Seite AHV.",
        source: "Merkblatt 3.06 Ziff. 1",
      },
      fund_capital: {
        title: "Pensionskasse: Frist für den Kapitalbezug",
        text: "Das Reglement kann eine Frist vorsehen, bis wann der Kapitalbezug angemeldet sein muss. Wie lang sie ist, steht nur dort: nachschlagen oder bei der Kasse fragen.",
        source: "BVG Art. 37 Abs. 4",
      },
      fund_consent: {
        title: "Pensionskasse: schriftliche Zustimmung des Partners",
        text: "Kapital zahlt die Kasse nur aus, wenn der Ehegatte oder der eingetragene Partner schriftlich zustimmt. Wie sie die Unterschrift verlangt, sagt die Kasse.",
        source: "BVG Art. 37a",
      },
      fz_consent: {
        title: "Freizügigkeit: schriftliche Zustimmung des Partners",
        text: "Als Kapital wird das Guthaben nur ausbezahlt, wenn der Ehegatte oder der eingetragene Partner schriftlich zustimmt.",
        source: "FZV Art. 16 Abs. 3",
      },
    },
    notes: "Gut zu wissen",
    noteMonth:
      "Jede Zeile nennt einen Monat. Wo es auf den Tag ankommt, steht es im Text.",
    noteRules:
      "Bei der Pensionskasse stehen hier die Grenzen des Gesetzes. Was deine Kasse zulässt und welche Fristen sie setzt, steht in ihrem Reglement.",
    noteTied:
      "Das Referenzalter der Pensionskasse, der Säule 3a und der Freizügigkeit ist dasselbe wie bei der AHV.",
    noteMissing:
      "Nicht aufgeführt sind Fristen für Einkäufe in die Pensionskasse und alles, was die Steuern betrifft.",
    source:
      "Quellen: AHVG und AHVV Stand 1. Januar 2026; BVG, BVV 2 und BVV 3 Stand 1. Januar 2025; FZV Stand 1. Januar 2024; Merkblätter 3.01, 3.04 und 3.06 der AHV/IV Stand 1. Januar 2026.",
  },
};

export type Catalog = typeof de;
