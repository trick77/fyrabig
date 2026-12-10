import type { Catalog } from "./de";

// Swiss Italian terms: cassa pensione, pilastro 3a, estratto del conto
// individuale, cassa di compensazione.
export const it = {
  title: "fyrabig",
  menu: {
    overview: "La tua situazione",
    pensions: "Previdenza",
    taxes: "Imposte",
    deadlines: "Termini",
    talk: "Colloquio",
    label: "Menu principale",
    language: "Lingua",
  },
  footer: {
    note: "I tuoi dati restano in questa installazione.",
    reset: "Ricominciare",
    confirm: "Cancellare tutti i dati e ricominciare da capo?",
    yes: "Sì, cancella tutto",
    no: "Annulla",
  },
  status: {
    loading: "Un momento …",
    loadFailed: "Non è stato possibile caricare i tuoi dati.",
    saveFailed:
      "Il salvataggio non è riuscito. Le tue risposte precedenti ci sono ancora, riprova per favore.",
    refused:
      "Questo dato non è stato accettato. Controllalo per favore; se è corretto, ricarica la pagina.",
    conflict:
      "Nel frattempo i tuoi dati sono stati modificati altrove. Ora vedi lo stato attuale; il tuo ultimo dato non è stato salvato.",
    dismiss: "Chiudere il messaggio",
    retry: "Riprova",
  },
  common: {
    next: "Avanti",
    change: "modifica",
    many: "Più risposte possibili",
    noneNext: "Niente di tutto ciò, avanti",
    shared: "In comune",
  },
  intro: {
    lead: "Benvenuto su fyrabig, lo strumento per il tuo passaggio al pensionamento.",
    why: "Prima di calcolare qualcosa devo conoscere la tua situazione: chi pianifica, quando vorresti smettere, quale previdenza hai e quali documenti ci sono già. Da qui risulta quali domande contano per te e che cosa ti manca ancora.",
    time: "Sono alcune domande brevi, ci vogliono circa due minuti. Puoi interrompere in qualsiasi momento: le tue risposte sono salvate, e la prossima volta riprendiamo esattamente da questo punto.",
    before:
      "Per non restare bloccato a metà strada, ecco in anticipo che cosa ti serve:",
    start: "Cominciamo",
    now: {
      sub: "Adesso",
      title: "Per questo colloquio",
      birth: "La tua data di nascita",
      partner: "Se pianificate in due: gli stessi dati per il tuo partner",
      canton: "Il tuo Cantone di domicilio",
      when: "Un’idea approssimativa di quando vorresti smettere",
      note: "Nessun importo, nessun caricamento. «Non lo so ancora» è anche una risposta.",
    },
    later: {
      sub: "Più tardi",
      title: "Per i calcoli",
      note: "Nel colloquio spunti soltanto ciò che hai già. Quello che manca finisce sulla tua lista.",
    },
  },
  resume: {
    named: "Bentornato, {{name}}. Eravamo a «{{station}}».",
    plain: "Bentornato. Eravamo a «{{station}}».",
  },
  done: {
    text: "Era l’ultima domanda. Grazie, {{name}}. La tua situazione è pronta, e da ora trovi il menu in alto.",
    go: "Vedere la tua situazione",
  },
  progress: {
    label: "Il tuo inizio",
    fresh: "Alcune domande brevi",
    freshRest: "circa due minuti",
    count: "Passo {{n}} di {{total}}",
    rest2: "ancora circa due minuti",
    rest1: "ancora circa un minuto",
    rest0: "quasi finito",
    editing: "Modificare una risposta",
    editingRest: "le altre risposte restano",
    all: "Tutte le domande hanno una risposta",
    allRest: "Puoi modificare ogni risposta.",
    open: "mostra tutto",
    close: "chiudi",
  },
  stations: {
    name: "Nome",
    birth: "Data di nascita",
    household: "Economia domestica",
    canton: "Cantone di domicilio",
    work: "Lavoro",
    when: "Momento",
    inventory: "Previdenza",
    docs: "Documenti",
    concerns: "Temi",
  },
  q: {
    name: {
      text: "Come devo chiamarti?",
      placeholder: "Nome o soprannome",
      ack: "Grazie, {{name}}.",
    },
    birth: {
      text: "Quando sei nato? Da qui risulteranno più tardi i tuoi termini.",
    },
    household: {
      text: "Pianifichi da solo o in due? A seconda dello stato civile, AVS, imposte e tutela dell’altro sono legate.",
    },
    partnerName: {
      text: "Come si chiama il tuo partner?",
      placeholder: "Nome",
    },
    partnerBirth: { text: "E qual è la data di nascita di {{partner}}?" },
    sex: {
      text: "Quale sesso è indicato sul tuo documento d’identità? Per le donne nate fino al 1969 l’AVS applica regole proprie.",
    },
    partnerSex: {
      text: "E quale sesso è indicato sul documento d’identità di {{partner}}?",
    },
    canton: {
      text: "In quale Cantone abiti? Le imposte al momento del prelievo variano da Cantone a Cantone. Il Comune lo chiediamo più tardi, quando si parlerà di imposte.",
      placeholder: "Scegliere il Cantone",
    },
    work: {
      text: "Come lavori oggi? Da questo dipende se e come sei affiliato a una cassa pensione.",
    },
    pensum: { text: "Con quale grado d’occupazione?" },
    work2: { text: "E come lavora {{partner}}?" },
    pensum2: { text: "Con quale grado d’occupazione?" },
    when: {
      text: "Quando vorresti smettere di lavorare, {{name}}? Basta un’idea approssimativa, puoi cambiarla in qualsiasi momento.",
      textIdle:
        "Quando vorresti percepire la tua rendita AVS, {{name}}? Basta un’idea approssimativa, puoi cambiarla in qualsiasi momento.",
    },
    when2: {
      text: "E {{partner}}?",
      textIdle: "E {{partner}}: quando deve iniziare la rendita AVS?",
      textWork: "E {{partner}}: quando deve finire l’attività lucrativa?",
    },
    inventory: {
      text: "Quale previdenza e quale patrimonio hai? Basta spuntare, gli importi verranno più tardi.",
      textPair:
        "Quale previdenza e quale patrimonio avete? La previdenza appartiene sempre a una persona, perciò lo chiedo per ciascuno di voi. Basta spuntare, gli importi verranno più tardi.",
      none: "Niente di tutto ciò",
    },
    docs: {
      text: "Quali documenti hai già a portata di mano? Quello che manca finisce sulla tua lista, ora non devi caricare nulla.",
      textPair:
        "Quali documenti avete già a portata di mano? Quello che manca finisce sulla tua lista, ora non devi caricare nulla.",
      none: "Ancora nessuno",
    },
    concerns: {
      text: "Per finire: che cosa ti preoccupa di più? Cominceremo da lì.",
      none: "Niente di particolare",
    },
  },
  date: {
    day: "Giorno",
    month: "Mese",
    year: "Anno",
    dd: "GG",
    mm: "MM",
    yyyy: "AAAA",
    invalid: "Indica giorno, mese e anno, per esempio 12 03 1968.",
  },
  opt: {
    sex: { female: "Donna", male: "Uomo" },
    household: {
      single: "Da solo",
      married: "In due, sposati",
      registered: "In due, unione domestica registrata",
      unmarried: "In due, non sposati",
    },
    work: {
      employed: "Dipendente",
      self_employed: "Indipendente",
      both: "Entrambi",
      none: "Attualmente senza attività lucrativa",
    },
    pensum: {
      "100": "100 %",
      "80-90": "Dall’80 al 90 %",
      "50-70": "Dal 50 al 70 %",
      "under-50": "Meno del 50 %",
    },
    when: {
      early: "Prima dell’età di riferimento",
      regular: "All’età di riferimento",
      later: "Più tardi",
      gradual: "Gradualmente, con un grado d’occupazione ridotto",
      unknown: "Non lo so ancora",
    },
    inventory: {
      pk: "Cassa pensione",
      fz: "Conto di libero passaggio",
      "3a": "Pilastro 3a",
      life: "Assicurazione sulla vita",
      home: "Abitazione di proprietà",
      savings: "Risparmi e titoli",
    },
    docs: {
      pk_statement: "Certificato di previdenza della cassa pensione",
      pk_rules: "Regolamento della cassa pensione",
      ahv_account: "Estratto del conto individuale AVS",
      ahv_forecast: "Calcolo anticipato della rendita AVS",
      "3a_statements": "Estratti dei conti del pilastro 3a",
      tax_return: "Ultima dichiarazione d’imposta",
    },
    docHints: {
      pk_statement:
        "Arriva ogni anno dalla tua cassa pensione, spesso anche nel portale online.",
      pk_rules:
        "Disponibile presso la tua cassa pensione o il datore di lavoro.",
      ahv_account: "Si ordina presso la cassa di compensazione.",
      ahv_forecast: "Si ordina presso la cassa di compensazione.",
      "3a_statements": "Presso la tua banca o assicurazione.",
      tax_return: "Nei tuoi documenti fiscali.",
    },
    concerns: {
      enough: "I soldi basteranno?",
      form: "Rendita o capitale?",
      early: "Posso smettere prima?",
      taxes: "Imposte al momento del prelievo",
      partner: "Il mio partner è tutelato?",
      deadlines: "Quali termini devo rispettare?",
    },
    canton: {
      AG: "Argovia",
      AI: "Appenzello Interno",
      AR: "Appenzello Esterno",
      BE: "Berna",
      BL: "Basilea Campagna",
      BS: "Basilea Città",
      FR: "Friburgo",
      GE: "Ginevra",
      GL: "Glarona",
      GR: "Grigioni",
      JU: "Giura",
      LU: "Lucerna",
      NE: "Neuchâtel",
      NW: "Nidvaldo",
      OW: "Obvaldo",
      SG: "San Gallo",
      SH: "Sciaffusa",
      SO: "Soletta",
      SZ: "Svitto",
      TG: "Turgovia",
      TI: "Ticino",
      UR: "Uri",
      VD: "Vaud",
      VS: "Vallese",
      ZG: "Zugo",
      ZH: "Zurigo",
    },
  },
  short: {
    single: "da solo",
    paired: "in due",
    pairedWith: "in due, con {{partner}}",
    pension: "{{answer}} (rendita AVS)",
    ticked: "{{n}} spuntati",
    docs: "{{n}} di {{total}} disponibili",
    topics_one: "{{count}} tema",
    topics_other: "{{count}} temi",
  },
  overview: {
    kicker: "La tua situazione",
    title: "Ecco che cosa sappiamo, {{name}}.",
    complete:
      "La tua situazione è registrata e tutti i documenti ci sono. Il prossimo passo sarà registrarne le cifre.",
    missing_one:
      "La tua situazione è registrata. Per i calcoli manca ancora un documento. Puoi procurartelo con calma, qui non va perso nulla.",
    missing_other:
      "La tua situazione è registrata. Per i calcoli mancano ancora {{count}} documenti. Puoi procurarteli con calma, qui non va perso nulla.",
    answers: "I tuoi dati",
    docs: "I tuoi documenti",
    present: "Disponibile",
    absent: "Manca ancora.",
    concerns: "Che cosa ti preoccupa",
    topics: "Temi possibili",
    need: "Ci serve ancora:",
    ready: "Tutti i documenti necessari ci sono.",
    compare: "Al confronto",
  },
  pension: {
    kicker: "Previdenza",
    title: "Rendita o capitale?",
    intro:
      "La cassa pensioni versa l’avere di vecchiaia come rendita, come capitale o in forma mista. Qui trovi le tre vie una accanto all’altra, con le cifre del tuo certificato di previdenza. Tutti gli importi sono al lordo delle imposte.",
    figures: "Cifre del certificato di previdenza",
    figuresHint:
      "Il certificato indica le prestazioni presumibili per una determinata età. Prendi le tre cifre che si riferiscono alla stessa età.",
    age: "Età a cui si riferiscono le cifre",
    capital: "Avere di vecchiaia presumibile, in franchi",
    yearly: "Rendita di vecchiaia presumibile all’anno, in franchi",
    rate: "Aliquota di conversione secondo queste cifre: {{rate}}",
    invalid: {
      age: "Un’età tra {{min}} e {{max}}.",
      amount:
        "Un importo in franchi interi. La rendita annua non può superare l’avere.",
      ret: "Un rendimento tra 0 e 10 per cento.",
    },
    assumptions: "Le tue ipotesi",
    share: "Quota di capitale nella via mista",
    shareValue: "{{share}} % di capitale",
    ret: "Rendimento del capitale prelevato, in per cento all’anno",
    retHint:
      "Quanto supponi di guadagnare all’anno con il capitale prelevato, dedotti i costi. Con 0 resta com’è.",
    variants: "Le tre vie",
    empty:
      "Appena età, avere e rendita sono inseriti, qui appare il confronto.",
    failed: "Non è stato possibile caricare il confronto.",
    allPension: "Tutto come rendita",
    mix: "Misto, {{share}} % di capitale",
    allCapital: "Tutto come capitale",
    perYear: "Rendita all’anno",
    once: "Capitale, una volta",
    lasts: "Il capitale basta fino all’età di (compresa)",
    forever: "senza limite",
    none: "–",
    household: "Economia domestica in totale",
    method:
      "«Il capitale basta fino a» significa: ogni anno si preleva dal capitale quanto si rinuncia in rendita per averlo, e il resto frutta il rendimento ipotizzato. Rincaro e imposte non sono considerati.",
    notes: "Buono a sapersi",
    noteQuarter:
      "La legge ti dà il diritto di ritirare come capitale un quarto dell’avere di vecchiaia che determina la tua prestazione di vecchiaia secondo la LPP. Il regolamento della tua cassa pensioni dice se è possibile di più.",
    noteDeadline:
      "Il regolamento può prevedere un termine entro cui il prelievo in capitale va annunciato.",
    noteConsent:
      "Chi è coniugato o vive in unione domestica registrata ha bisogno del consenso scritto del coniuge o del partner per il versamento in capitale.",
    source: "Fonte: LPP art. 37 e 37a, stato 1° gennaio 2025.",
  },
  tabs: { ahv: "AVS", pension: "Cassa pensioni" },
  ahv: {
    kicker: "Previdenza",
    title: "AVS: prima o dopo?",
    intro:
      "La rendita di vecchiaia dell’AVS inizia all’età di riferimento. Puoi anticiparla di due anni al massimo, e allora è più bassa, oppure rinviarla da uno a cinque anni, e allora è più alta. Qui i tre momenti stanno uno accanto all’altro. Tutti gli importi sono al lordo delle imposte.",
    figures: "Importo del calcolo anticipato della rendita",
    figuresHint:
      "Su richiesta, la cassa di compensazione calcola a quanto ammonterà presumibilmente la tua rendita di vecchiaia all’età di riferimento. Riporta la rendita mensile così come vi figura.",
    pension: "Rendita di vecchiaia al mese all’età di riferimento, in franchi",
    early: "«Prima» significa: tanti mesi prima dell’età di riferimento",
    late: "«Dopo» significa: tanti mesi dopo l’età di riferimento",
    reference: "Età di riferimento: {{age}}. La rendita inizia a {{from}}.",
    invalid: {
      pension: "Un importo al mese in franchi interi, al massimo {{max}}.",
      months: "Un numero tra {{min}} e {{max}}.",
    },
    transition:
      "Le donne nate dal 1961 al 1969 hanno aliquote di riduzione proprie in caso di anticipo e, senza anticipo, un supplemento di rendita. Entrambi dipendono dal reddito e qui non sono ancora calcolati: vedi solo la rendita all’età di riferimento.",
    former:
      "Per le donne nate fino al 1960 vale l’età di riferimento di 64 anni del diritto anteriore. L’anticipo e il rinvio non sono calcolati in questo caso.",
    variants: "I tre momenti",
    empty:
      "Non appena la rendita mensile è registrata, i momenti figurano qui uno accanto all’altro.",
    failed: "Non è stato possibile caricare il calcolo.",
    kind: {
      early: "Prima",
      reference: "All’età di riferimento",
      late: "Dopo",
    },
    from: "Rendita da",
    atAge: "Età {{age}}",
    age: "{{years}}",
    ageMonths_one: "{{years}} anni e {{count}} mese",
    ageMonths_other: "{{years}} anni e {{count}} mesi",
    reduction: "Riduzione",
    supplement: "Supplemento",
    monthly: "Rendita al mese",
    yearly: "Rendita all’anno, con la 13a rendita",
    even: "Punto di recupero",
    use: "Prendere per la somma",
    used: "Scelto per la somma",
    method:
      "Punto di recupero: l’età a partire dalla quale la rendita percepita più tardi ha versato in totale più di quella percepita prima. Il confronto è sempre con la rendita all’età di riferimento. Sono contate le rendite mensili, senza rincaro, interessi e imposte.",
    sum: "Sommato",
    sumEmpty:
      "Non appena la rendita mensile è registrata per tutti, qui figura la somma.",
    sumHint: "Con il momento che hai scelto sopra.",
    sumHintPair:
      "Con il momento che avete scelto sopra per ciascuno. La tabella mostra da quando cambia qualcosa.",
    together: "Insieme al mese",
    capped:
      "Le due rendite di una coppia sposata ammontano insieme al massimo a {{ceiling}} al mese (limitazione, stato {{year}}). Non appena entrambi hanno raggiunto l’età di riferimento o anticipano la rendita, le due rendite sono ridotte in proporzione, anche se uno rinvia la propria. Il supplemento per il rinvio si aggiunge dopo, la riduzione per l’anticipo è dedotta dopo.",
    uncapped:
      "Le vostre due rendite restano insieme sotto il limite di {{ceiling}} al mese a partire dal quale le rendite di una coppia sposata sono ridotte (limitazione, stato {{year}}).",
    sumAhv: "AVS all’anno, con la 13a rendita",
    sumFund: "Cassa pensioni all’anno, via mista",
    sumTotal: "Insieme all’anno",
    fundMissing:
      "La rendita della cassa pensioni si aggiunge non appena le cifre sono registrate sotto «Cassa pensioni».",
    notes: "Buono a sapersi",
    noteEarly:
      "Fino all’età di riferimento la rendita anticipata è per lo più un po’ più bassa di quella indicata qui: poiché mancano ancora anni di contribuzione, in questo periodo l’AVS versa una rendita parziale. All’età di riferimento la rendita è ricalcolata. Chiedi un calcolo anticipato specifico per l’anticipo.",
    noteContrib:
      "Chi anticipa la rendita continua a pagare i contributi AVS fino all’età di riferimento.",
    noteDefer:
      "Il rinvio va annunciato al più tardi un anno dopo l’età di riferimento. In seguito puoi richiedere la rendita per qualsiasi mese; non fissi una durata in anticipo.",
    noteLow:
      "Per i redditi medi bassi la legge prevede aliquote di riduzione più basse in caso di anticipo. Qui non se ne tiene conto.",
    noteCouple:
      "Non appena entrambi i coniugi hanno raggiunto l’età di riferimento, l’AVS divide a metà i redditi degli anni di matrimonio e ricalcola le due rendite. Prendi quindi gli importi che il calcolo anticipato indica per questo periodo. Se la durata di contribuzione è incompleta, il limite è più basso; qui non se ne tiene conto.",
    noteTransition:
      "Il supplemento di rendita per le donne nate dal 1961 al 1969 si aggiunge alla rendita e non è soggetto alla limitazione. Non è compreso nelle cifre indicate qui.",
    noteRates:
      "Le aliquote di riduzione e di aumento sono quelle oggi in vigore. Il Consiglio federale le riesamina almeno ogni dieci anni e può fissarle di nuovo: per chi percepisce la rendita solo fra alcuni anni possono valere altre aliquote.",
    aboveMaximum:
      "È più della rendita di vecchiaia massima, {{max}} al mese (stato {{year}}). Si intende la rendita di una sola persona, senza supplemento per il rinvio.",
    source:
      "Fonti: LAVS art. 21, 34, 34ter, 35, 39, 40 e 40a, OAVS art. 55ter e 56bis, promemoria 3.01 e 3.04 dell’AVS/AI. Importi: stato {{year}}.",
  },
} satisfies Catalog;
