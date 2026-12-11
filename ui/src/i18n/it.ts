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
    draft:
      "Senza conto le tue risposte restano in questo browser; vengono salvate solo con un conto.",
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
    expired: "Non sei più connesso. Accedi di nuovo.",
    noSession:
      "L’accesso è riuscito, ma il tuo browser non l’ha conservato. A questo indirizzo funziona solo con HTTPS.",
    failed: "Non ha funzionato. Riprova, per favore.",
  },
  account: {
    signIn: "Accedi",
    signOut: "Esci",
    email: "Indirizzo e-mail",
    password: "Password",
    newPassword: "Nuova password",
    repeat: "Ripeti la password",
    current: "Password attuale",
    code: "Codice di recupero",
    passwordRule: "Almeno 10 caratteri.",
    register: {
      lead: "Era l’ultima domanda. Grazie, {{name}}.",
      why: "Finora le tue risposte sono solo in questo browser. Crea ora un conto: così restano salvate e ritrovi la tua situazione da qualsiasi dispositivo.",
      noMail:
        "L’indirizzo è il tuo nome d’accesso. fyrabig non ti invia mai e-mail.",
      go: "Crea il conto",
    },
    recoveryCode: {
      title: "Il tuo codice di recupero",
      renewed:
        "La tua password è stata cambiata. Il codice precedente non vale più, questo è quello nuovo.",
      requested: "Il codice precedente non vale più, questo è quello nuovo.",
      text: "Con questo codice imposti una nuova password se dimentichi la tua. Non c’è altro modo per rientrare nel tuo conto: fyrabig non invia e-mail.",
      once: "Viene mostrato solo questa volta. Annotalo o conservalo nel tuo gestore di password.",
      go: "L’ho annotato",
    },
    login: {
      title: "Accedi",
      forgot: "Password dimenticata?",
      fresh: "Non hai ancora un conto?",
      start: "Rispondi prima ad alcune domande",
    },
    recover: {
      title: "Imposta una nuova password",
      text: "Ti serve il tuo codice di recupero: l’ultimo che hai annotato.",
      go: "Imposta la password",
      back: "Torna all’accesso",
    },
    manage: {
      title: "Conto",
      as: "Hai effettuato l’accesso come {{email}}.",
      back: "Torna ai tuoi dati",
      change: "Cambia la password",
      changed:
        "La tua password è stata cambiata. Sugli altri dispositivi ora sei disconnesso.",
      code: "Codice di recupero",
      codeText:
        "Se non hai più il codice, qui ne crei uno nuovo. Quello precedente non varrà più.",
      codePassword: "Password per il nuovo codice",
      codeGo: "Crea un nuovo codice",
      everywhere: "Disconnetti ovunque",
      everywhereText:
        "Ti disconnette su tutti i dispositivi, anche su questo. «Esci» in fondo alla pagina vale solo per questo browser.",
      everywhereGo: "Disconnetti su tutti i dispositivi",
      remove: "Elimina il conto",
      removeText:
        "Elimina il tuo conto e tutti i dati che contiene. Non si può annullare.",
      removePassword: "Password per conferma",
      removeGo: "Elimina il conto e tutti i dati",
    },
    err: {
      email: "Questo non è un indirizzo e-mail.",
      short: "La password deve avere almeno 10 caratteri.",
      long: "La password è troppo lunga.",
      mismatch: "Le due password non coincidono.",
      invalid: "Questo dato non è stato accettato. Controllalo, per favore.",
      taken: "Per questo indirizzo esiste già un conto.",
      draft:
        "Le tue risposte del colloquio non sono state accettate. Ricomincia il colloquio, in fondo alla pagina.",
      credentials: "Indirizzo e-mail o password non corretti.",
      code: "Indirizzo e-mail o codice non corretti.",
      wrong: "La password non è corretta.",
      throttled: "Troppi tentativi. Attendi un momento e riprova.",
      closed: "Qui non è possibile creare nuovi conti.",
      failed: "Non ha funzionato. Riprova, per favore.",
    },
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
  taxes: {
    kicker: "Imposte",
    title: "Quanto costa il prelievo in capitale?",
    intro:
      "Chi preleva in capitale un avere della cassa pensione, di un conto di libero passaggio o del pilastro 3a paga una volta un’imposta: a Confederazione, Cantone, Comune e Chiesa, separatamente dagli altri redditi. Ciò che è versato nello stesso anno viene sommato. Qui il tuo piano sta accanto al prelievo di tutto nello stesso anno.",
    introOnly:
      "Chi preleva in capitale un avere della cassa pensione, di un conto di libero passaggio o del pilastro 3a paga una volta un’imposta: a Confederazione, Cantone e Comune, separatamente dagli altri redditi. Ciò che è versato nello stesso anno viene sommato. Qui il tuo piano sta accanto al prelievo di tutto nello stesso anno.",
    where: "Domicilio e confessione",
    whereHint:
      "Abiti nel Cantone {{canton}}. Il Comune determina il moltiplicatore d’imposta, la confessione l’imposta di culto.",
    whereOnly: "Domicilio",
    whereOnlyHint:
      "Abiti nel Cantone {{canton}}. Il Comune determina il moltiplicatore d’imposta. In questo Cantone non c’è imposta di culto.",
    municipality: "Comune di domicilio",
    confession: "Confessione",
    confessionOf: "Confessione di {{name}}",
    children: "Figli nell’economia domestica",
    childrenOf: "Figli nell’economia domestica di {{name}}",
    childrenHint:
      "I figli nell’economia domestica determinano la tariffa se sei tassato da solo. Conta l’anno del prelievo, non oggi.",
    childrenBoth:
      "Per i figli comuni la tariffa più favorevole vale per uno solo di voi.",
    childrenNo: "No",
    childrenYes: "Sì, provvede al loro sostentamento",
    noteParent:
      "Chi è tassato da solo, vive in comunione domestica con figli e provvede in modo essenziale al loro sostentamento paga secondo la tariffa dei coniugati. Per ogni figlio vale per un solo genitore.",
    noteParentVaud:
      "Chi è tassato da solo, vive in comunione domestica con figli e provvede in modo essenziale al loro sostentamento paga l’imposta federale secondo la tariffa dei coniugati. Il Cantone di Vaud non lo prevede per i prelievi in capitale.",
    noteParentOneRate:
      "Chi è tassato da solo, vive in comunione domestica con figli e provvede in modo essenziale al loro sostentamento paga l’imposta federale secondo la tariffa dei coniugati. Il Cantone di {{canton}} tassa i prelievi in capitale alla stessa aliquota per tutti.",
    noteAge:
      "Il Ticino converte un prelievo in capitale in una rendita secondo l’età e il sesso e lo tassa all’aliquota di questa rendita, almeno il 2 e al massimo il 3 per cento. L’età è l’anno del versamento meno l’anno di nascita.",
    noteThurgau:
      "In Turgovia i comuni scolastici e parrocchiali non coincidono con i comuni politici. Il calcolo usa il moltiplicatore totale che il Cantone indica per il Comune: quello delle frazioni più popolose. Secondo la frazione, l’imposta se ne discosta.",
    choose: "Da scegliere",
    confessions: {
      reformed: "Evangelica riformata",
      catholic: "Cattolica romana",
      christ_catholic: "Cattolica cristiana",
      none: "Altra o nessuna",
    },
    assets: "Averi e anno del prelievo",
    assetsHint:
      "Inserisci separatamente ogni avere che vuoi prelevare in capitale, con l’anno del versamento. Sposta gli anni e guarda che cosa cambia.",
    asset: "Avere {{n}}",
    kind: "Tipo",
    kinds: {
      pk: "Cassa pensione",
      fz: "Libero passaggio",
      "3a": "Pilastro 3a",
    },
    label: "Denominazione (facoltativa)",
    amount: "Importo, in franchi",
    year: "Anno del versamento",
    invalidYear: "Indica un anno tra {{min}} e {{max}}.",
    add: "Aggiungi un avere",
    remove: "Rimuovi",
    takeOver: "Riprendi il capitale da «Rendita o capitale»: {{amount}}",
    compare: "Le due vie a confronto",
    plan: "Il tuo piano",
    together: "Tutto nello stesso anno",
    sum: "Tutti gli anni insieme",
    drawn: "Prelievo",
    federal: "Confederazione",
    canton: "Cantone",
    municipal: "Comune",
    church: "Chiesa",
    total: "Imposte",
    open: "ancora aperto",
    same: "Il tuo piano preleva tutto nello stesso anno: non c’è differenza.",
    equal:
      "Il tuo piano costa le stesse imposte del prelievo di tutto nello stesso anno.",
    noDirectory: "Non è stato possibile caricare i comuni.",
    less: "Il tuo piano costa {{amount}} di imposte in meno rispetto al prelievo di tutto nello stesso anno.",
    more: "Il tuo piano costa {{amount}} di imposte in più rispetto al prelievo di tutto nello stesso anno.",
    empty: "Appena un avere ha un importo e un anno, qui figurano le imposte.",
    failed: "Non è stato possibile calcolare le imposte.",
    noCanton:
      "La tariffa del Cantone {{canton}} non è ancora registrata. Per ora è calcolata solo l’imposta federale; Cantone, Comune e Chiesa si aggiungono e sono di solito la parte maggiore.",
    noMunicipality:
      "Senza il Comune di domicilio, le imposte del Comune e della Chiesa mancano nei totali.",
    noCommune:
      "Senza il Comune di domicilio, l’imposta comunale manca nei totali.",
    noConfession:
      "Finché manca una confessione, l’imposta di culto nei totali non è completa.",
    unrecorded:
      "Come la Chiesa della confessione scelta tassa un prelievo in capitale non è ancora registrato qui. L’imposta di culto manca nei totali.",
    needsBirth:
      "Il Ticino converte un prelievo in capitale in una rendita secondo l’età e il sesso. Senza la data di nascita e il sesso del colloquio è calcolata solo l’imposta federale.",
    notes: "Buono a sapersi",
    noteYear:
      "Tutti i prelievi in capitale dello stesso anno vengono sommati e tassati insieme. Più alta è la somma, più alta è l’aliquota.",
    noteYearJoint:
      "Tutti i prelievi in capitale dello stesso anno vengono sommati e tassati insieme, per i coniugi e i partner registrati quelli di entrambi. Più alta è la somma, più alta è l’aliquota.",
    noteYearApart:
      "Tutti i prelievi in capitale dello stesso anno vengono sommati e tassati insieme. La Confederazione somma quelli di entrambi i coniugi o partner registrati; il Cantone di {{canton}} tassa i prelievi di ogni persona separatamente. Più alta è la somma, più alta è l’aliquota.",
    noteToday:
      "Il calcolo usa le tariffe e i moltiplicatori di oggi, anche per gli anni futuri. Entrambi cambiano di anno in anno.",
    noteVaries:
      "Nel tuo Comune i moltiplicatori variano secondo il quartiere. Il calcolo usa il primo indicato dall’elenco ufficiale.",
    noteFractions:
      "Nel tuo Comune le frazioni prelevano un’imposta propria. Il calcolo usa il coefficiente che l’elenco ufficiale indica per il Comune; secondo la frazione l’imposta se ne discosta.",
    noteEstimate:
      "È una stima. Fa stato la tassazione dell’autorità fiscale; se un prelievo in più parti è possibile lo decide il tuo istituto di previdenza.",
    source: "Fonti: LIFD art. 36 e 38, tariffa {{year}}.",
    sourceCanton: {
      AG: "Legge tributaria del Cantone di Argovia §§ 43 e 45, tariffa {{year}}.",
      AR: "Legge tributaria del Cantone di Appenzello Esterno art. 41, tariffa {{year}}.",
      BE: "Legge tributaria del Cantone di Berna art. 44, tariffa {{year}}.",
      BL: "Legge tributaria del Cantone di Basilea Campagna § 36, tariffa {{year}}.",
      BS: "Legge tributaria del Cantone di Basilea Città §§ 39 e 228, tariffa {{year}}.",
      GE: "Legge sull’imposizione delle persone fisiche del Cantone di Ginevra (LIPP) art. 41 e 45, tariffa {{year}}.",
      FR: "Legge sulle imposte cantonali dirette del Cantone di Friburgo (LICD) art. 39, tariffa {{year}}.",
      GL: "Legge tributaria del Cantone di Glarona art. 36, stato {{year}}.",
      GR: "Legge tributaria del Cantone dei Grigioni art. 39 e 40a, tariffa {{year}}; importi adeguati al rincaro secondo il Foglio cantonale dell’Amministrazione federale delle contribuzioni.",
      JU: "Legge tributaria del Cantone di Giura (LI) art. 37, tariffa {{year}}.",
      LU: "Legge tributaria del Cantone di Lucerna §§ 58 e 259f, tariffa {{year}}.",
      NE: "Legge sulle contribuzioni dirette del Cantone di Neuchâtel (LCdir) art. 40bquater e 42, tariffa {{year}}.",
      NW: "Legge tributaria del Cantone di Nidvaldo art. 40 e 42, tariffa {{year}}.",
      OW: "Legge tributaria del Cantone di Obvaldo art. 38 e 40, stato {{year}}.",
      SG: "Legge tributaria del Cantone di San Gallo art. 52, stato {{year}}.",
      SH: "Legge tributaria del Cantone di Sciaffusa art. 38 e 40, tariffa {{year}}.",
      SO: "Legge tributaria del Cantone di Soletta §§ 44 e 47, tariffa {{year}}.",
      TG: "Legge tributaria del Cantone di Turgovia § 39, stato {{year}}.",
      TI: "Legge tributaria del Cantone Ticino (LT) art. 35 e 38, tariffa {{year}}; conversione in rendita secondo la tabella dell’AFC (circolare 3/2009 della Divisione delle contribuzioni).",
      UR: "Legge sulle imposte dirette nel Cantone di Uri art. 45, stato {{year}}.",
      VD: "Legge sulle imposte dirette cantonali del Cantone di Vaud (LI) art. 47 e 49, tariffa {{year}}.",
      ZH: "Legge tributaria del Cantone di Zurigo §§ 35 e 37, tariffa {{year}}.",
    },
    sourceMultipliers: {
      AG: "Moltiplicatori {{year}}: Ufficio cantonale delle contribuzioni di Argovia.",
      AR: "Moltiplicatori {{year}}: Amministrazione fiscale del Cantone di Appenzello Esterno.",
      BE: "Moltiplicatori {{year}}: Amministrazione delle contribuzioni del Cantone di Berna.",
      BL: "Moltiplicatori {{year}}: Ufficio di statistica del Cantone di Basilea Campagna.",
      BS: "Moltiplicatori {{year}} di Riehen e Bettingen: Amministrazione delle contribuzioni di Basilea Città. La città di Basilea non riscuote imposte comunali.",
      GE: "Centesimi addizionali comunali {{year}}: Cantone di Ginevra, Service des affaires communales.",
      FR: "Coefficienti comunali {{year}}: Cantone di Friburgo, Servizio dei comuni; coefficienti delle parrocchie: open data del Cantone di Friburgo.",
      GL: "Imposte comunali e di culto {{year}}: Amministrazione fiscale del Cantone di Glarona.",
      GR: "Moltiplicatori comunali {{year}}: Amministrazione fiscale del Cantone dei Grigioni.",
      JU: "Quozienti d’imposta {{year}} dei comuni e aliquote delle imposte ecclesiastiche: Cantone di Giura, Service des contributions.",
      LU: "Unità d’imposta {{year}}: Servizio delle contribuzioni del Cantone di Lucerna.",
      NE: "Coefficienti comunali {{year}}: Cantone di Neuchâtel, Service des contributions.",
      NW: "Moltiplicatori {{year}}, sconti dedotti: Ufficio delle imposte del Cantone di Nidvaldo.",
      OW: "Moltiplicatori {{year}}: Amministrazione fiscale del Cantone di Obvaldo.",
      SG: "Moltiplicatori {{year}}: Ufficio cantonale delle contribuzioni di San Gallo.",
      SH: "Moltiplicatori {{year}}: Amministrazione fiscale del Cantone di Sciaffusa.",
      SO: "Moltiplicatori {{year}}: Ufficio dei comuni del Cantone di Soletta; Dornach secondo la decisione del Consiglio di Stato del 30 giugno 2026.",
      TG: "Moltiplicatori {{year}}: Ufficio di statistica e dei dati del Cantone di Turgovia.",
      TI: "Moltiplicatori comunali {{year}}: Cantone Ticino, Divisione delle contribuzioni.",
      UR: "Moltiplicatori {{year}}: Ufficio delle imposte del Cantone di Uri.",
      VD: "Moltiplicatori comunali {{year}}: Statistique Vaud.",
      ZH: "Moltiplicatori {{year}}: Ufficio di statistica del Cantone di Zurigo.",
    },
    sourceDirectory:
      "Comuni: elenco ufficiale dell’Ufficio federale di statistica, stato al {{date}}.",
  },
  deadlines: {
    kicker: "Termini",
    title: "Che cosa fare, ed entro quando",
    intro:
      "Sulla via del pensionamento ci sono scadenze che non si recuperano. Eccole per te, calcolate dalla data di nascita e dal momento che hai scelto per la rendita AVS. Ciò che solo il regolamento della tua cassa pensioni stabilisce figura senza data.",
    dates: "Le tue scadenze",
    datesOf: "Scadenze di {{name}}",
    draw: {
      early: "Calcolato con la rendita AVS prima dell’età di riferimento.",
      reference: "Calcolato con la rendita AVS all’età di riferimento.",
      late: "Calcolato con la rendita AVS dopo l’età di riferimento.",
    },
    change: "Cambiare il momento nella pagina AVS",
    fixed:
      "Per questo anno di nascita la riscossione prima o dopo non è calcolata, vedi la pagina AVS.",
    span: "da {{from}} a {{until}}",
    state: {
      over: "passato",
      since: "possibile da allora",
      reached: "raggiunto",
    },
    open: "Senza data",
    unknown:
      "Per questo servono la data di nascita e il sesso indicati nel colloquio.",
    failed: "Non è stato possibile caricare i termini.",
    item: {
      ahv_earliest: {
        title: "AVS: anticipazione possibile al più presto da questo mese",
        text: "La rendita di vecchiaia può essere anticipata dai 63 anni compiuti, per l’inizio di qualsiasi mese.",
        source: "LAVS art. 40",
      },
      ahv_register: {
        title: "Richiedere la rendita AVS",
        text: "Presenta la richiesta (modulo 318.370) alla cassa di compensazione: circa tre o quattro mesi prima di raggiungere l’età di riferimento, in caso di anticipazione prima dell’inizio desiderato della rendita. Le serve tempo per procurarsi i documenti e calcolare la rendita.",
        source: "Promemoria 3.01 n. 8, promemoria 3.04 n. 6",
      },
      ahv_apply: {
        title: "Anticipazione AVS: ultimo giorno per la richiesta",
        text: "La richiesta deve essere presentata al più tardi l’ultimo giorno di questo mese, e devi poterlo dimostrare. Altrimenti la rendita inizia un mese dopo. L’anticipazione non può essere richiesta retroattivamente.",
        source: "Promemoria 3.04 n. 6",
      },
      ahv_start: {
        title: "Inizio della rendita AVS, come scelto",
        text: "Il primo mese con rendita secondo il momento che hai scelto nella pagina AVS.",
        source: "LAVS art. 39 e 40",
      },
      ahv_contributions: {
        title: "Contributi AVS senza attività fino alla fine di questo mese",
        text: "Chi smette di lavorare prima dell’età di riferimento paga eventualmente i contributi come persona senza attività lucrativa, fino alla fine del mese in cui raggiunge l’età di riferimento. Vale anche con la rendita anticipata.",
        source: "LAVS art. 3, promemoria 3.04 n. 8",
      },
      ahv_reference: {
        title: "Rendita AVS all’età di riferimento da questo mese",
        text: "Il diritto alla rendita senza riduzione né supplemento nasce il primo giorno del mese successivo a quello in cui è raggiunta l’età di riferimento.",
        source: "LAVS art. 21",
      },
      ahv_defer: {
        title: "Dichiarare il rinvio AVS al più tardi ora",
        text: "Chi vuole rinviare la rendita deve farlo valere al più tardi un anno dopo aver raggiunto l’età di riferimento: contrassegnando la rubrica nel modulo 318.370. Trascorso il termine, la rendita è fissata senza supplemento.",
        source: "OAVS art. 55quater, promemoria 3.04 n. 18 e 19",
      },
      ahv_call: {
        title: "Richiedere il versamento della rendita AVS rinviata",
        text: "La rendita rinviata è versata al più presto dal mese successivo alla richiesta di versamento (modulo 318.386). Per l’inizio scelto, la richiesta deve giungere alla cassa di compensazione al più tardi in questo mese.",
        source: "Promemoria 3.04 n. 21",
      },
      ahv_latest: {
        title: "Fine del rinvio AVS al più tardi",
        text: "La rendita non può essere rinviata per più di cinque anni. Anche allora devi richiederne il versamento per iscritto.",
        source: "LAVS art. 39, promemoria 3.04 n. 22",
      },
      fund_earliest: {
        title:
          "Cassa pensioni: pensionamento più precoce che un regolamento può prevedere",
        text: "Nessun regolamento può prevedere il pensionamento prima dei 58 anni compiuti. Dai 63 anni compiuti l’anticipazione è prevista dalla legge; il regolamento della tua cassa dice se da lei è possibile prima.",
        source: "OPP 2 art. 1i, LPP art. 13",
      },
      fund_latest: {
        title: "Cassa pensioni: fine del rinvio al più tardi",
        text: "La prestazione di vecchiaia può essere rinviata solo finché eserciti un’attività lucrativa, e al più tardi fino ai 70 anni compiuti.",
        source: "LPP art. 13 e 13b",
      },
      "3a_earliest": {
        title: "Pilastro 3a: prelievo possibile al più presto da questo mese",
        text: "L’avere può essere versato al più presto cinque anni prima dell’età di riferimento. Prima solo in casi particolari, per esempio per un’abitazione di proprietà a uso proprio.",
        source: "OPP 3 art. 3",
      },
      "3a_due": {
        title: "Il pilastro 3a giunge a scadenza",
        text: "L’avere scade al raggiungimento dell’età di riferimento, salvo che tu dimostri di continuare a esercitare un’attività lucrativa.",
        source: "OPP 3 art. 3",
      },
      "3a_latest": {
        title: "Pilastro 3a: fine del rinvio al più tardi",
        text: "Chi continua a esercitare un’attività lucrativa può rinviare il prelievo di cinque anni al massimo oltre l’età di riferimento.",
        source: "OPP 3 art. 3",
      },
      fz_earliest: {
        title:
          "Libero passaggio: prelievo possibile al più presto da questo mese",
        text: "L’avere di un conto o di una polizza di libero passaggio può essere versato al più presto cinque anni prima dell’età di riferimento.",
        source: "OLP art. 16",
      },
      fz_due: {
        title: "Il libero passaggio giunge a scadenza",
        text: "L’avere scade al raggiungimento dell’età di riferimento, salvo che tu dimostri di continuare a esercitare un’attività lucrativa.",
        source: "OLP art. 16",
      },
      fz_latest: {
        title: "Libero passaggio: fine del rinvio al più tardi",
        text: "Chi continua a esercitare un’attività lucrativa può rinviare il prelievo di cinque anni al massimo oltre l’età di riferimento.",
        source: "OLP art. 16",
      },
      ahv_forecast: {
        title: "Richiedere il calcolo anticipato della rendita",
        text: "Manca ancora tra i documenti. La cassa di compensazione lo allestisce su richiesta; senza, manca la cifra per la pagina AVS.",
        source: "Promemoria 3.06 n. 1",
      },
      fund_capital: {
        title: "Cassa pensioni: termine per il prelievo in capitale",
        text: "Il regolamento può prevedere un termine per annunciare il prelievo in capitale. La sua durata figura solo lì: consultalo o chiedi alla cassa.",
        source: "LPP art. 37 cpv. 4",
      },
      fund_consent: {
        title: "Cassa pensioni: consenso scritto del partner",
        text: "La cassa versa il capitale solo se il coniuge o il partner registrato acconsente per iscritto. La cassa indica in che forma esige la firma.",
        source: "LPP art. 37a",
      },
      fz_consent: {
        title: "Libero passaggio: consenso scritto del partner",
        text: "L’avere è versato in capitale solo se il coniuge o il partner registrato acconsente per iscritto.",
        source: "OLP art. 16 cpv. 3",
      },
    },
    notes: "Buono a sapersi",
    noteMonth:
      "Ogni riga indica un mese. Dove conta il giorno, lo dice il testo.",
    noteRules:
      "Per la cassa pensioni qui figurano i limiti della legge. Ciò che la tua cassa ammette e i termini che fissa si trovano nel suo regolamento.",
    noteTied:
      "L’età di riferimento della cassa pensioni, del pilastro 3a e del libero passaggio è la stessa dell’AVS.",
    noteMissing:
      "Non figurano qui i termini per i riscatti nella cassa pensioni né tutto ciò che riguarda le imposte.",
    source:
      "Fonti: LAVS e OAVS, stato 1° gennaio 2026; LPP, OPP 2 e OPP 3, stato 1° gennaio 2025; OLP, stato 1° gennaio 2024; promemoria 3.01, 3.04 e 3.06 dell’AVS/AI, stato 1° gennaio 2026.",
  },
} satisfies Catalog;
