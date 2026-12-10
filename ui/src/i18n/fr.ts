import type { Catalog } from "./de";

// Swiss French terms: caisse de pension, pilier 3a, extrait du compte
// individuel, caisse de compensation.
export const fr = {
  title: "fyrabig",
  menu: {
    overview: "Ta situation",
    pensions: "Prévoyance",
    taxes: "Impôts",
    deadlines: "Délais",
    talk: "Entretien",
    label: "Menu principal",
    language: "Langue",
  },
  footer: {
    note: "Tes données restent dans cette installation.",
    reset: "Recommencer",
    confirm: "Effacer toutes les données et recommencer au début ?",
    yes: "Oui, tout effacer",
    no: "Annuler",
  },
  status: {
    loading: "Un instant …",
    loadFailed: "Tes données n’ont pas pu être chargées.",
    saveFailed:
      "L’enregistrement a échoué. Tes réponses précédentes sont toujours là, merci de réessayer.",
    refused:
      "Cette saisie n’a pas été acceptée. Merci de la vérifier ; si elle est correcte, recharge la page.",
    conflict:
      "Tes données ont été modifiées ailleurs entre-temps. Tu vois maintenant l’état actuel ; ta dernière saisie n’a pas été enregistrée.",
    dismiss: "Fermer le message",
    retry: "Réessayer",
  },
  common: {
    next: "Continuer",
    change: "modifier",
    many: "Plusieurs réponses possibles",
    noneNext: "Rien de tout cela, continuer",
    shared: "En commun",
  },
  intro: {
    lead: "Bienvenue sur fyrabig, l’outil pour ton passage à la retraite.",
    why: "Avant de calculer quoi que ce soit, je dois connaître ta situation : qui planifie, quand tu aimerais arrêter, quelle prévoyance tu as et quels documents sont déjà là. On en déduit quelles questions comptent pour toi et ce qui te manque encore.",
    time: "Ce sont neuf questions courtes, il faut environ deux minutes. Tu peux arrêter à tout moment : tes réponses sont enregistrées, et la prochaine fois nous reprenons exactement à cet endroit.",
    before:
      "Pour que tu ne restes pas bloqué en cours de route, voici d’abord ce qu’il te faut :",
    start: "C’est parti",
    now: {
      sub: "Maintenant",
      title: "Pour cet entretien",
      birth: "Ta date de naissance",
      partner:
        "Si vous planifiez à deux : les mêmes informations pour ton partenaire",
      canton: "Ton canton de domicile",
      when: "Une idée approximative du moment où tu aimerais arrêter",
      note: "Pas de montants, pas de téléversement. « Je ne sais pas encore » est aussi une réponse.",
    },
    later: {
      sub: "Plus tard",
      title: "Pour les calculs",
      note: "Dans l’entretien, tu coches seulement ce que tu as déjà. Ce qui manque va sur ta liste.",
    },
  },
  resume: {
    named: "Bon retour, {{name}}. Nous en étions à « {{station}} ».",
    plain: "Bon retour. Nous en étions à « {{station}} ».",
  },
  done: {
    text: "C’était la dernière question. Merci, {{name}}. Ta situation est prête, et le menu se trouve désormais en haut.",
    go: "Voir ta situation",
  },
  progress: {
    label: "Ton entrée en matière",
    fresh: "Neuf questions courtes",
    freshRest: "environ deux minutes",
    count: "Question {{n}} sur 9",
    rest2: "encore deux minutes environ",
    rest1: "encore une minute environ",
    rest0: "presque terminé",
    editing: "Modifier une réponse",
    editingRest: "les autres réponses restent",
    all: "Les neuf questions ont une réponse",
    allRest: "Tu peux modifier chaque réponse.",
    open: "tout afficher",
    close: "fermer",
  },
  stations: {
    name: "Nom",
    birth: "Date de naissance",
    household: "Ménage",
    canton: "Canton de domicile",
    work: "Travail",
    when: "Moment",
    inventory: "Prévoyance",
    docs: "Documents",
    concerns: "Préoccupations",
  },
  q: {
    name: {
      text: "Comment dois-je t’appeler ?",
      placeholder: "Prénom ou surnom",
      ack: "Merci, {{name}}.",
    },
    birth: {
      text: "Quand es-tu né ? Tes délais en découleront plus tard.",
    },
    household: {
      text: "Planifies-tu seul ou à deux ? Selon l’état civil, l’AVS, les impôts et la protection de l’autre sont liés.",
    },
    partnerName: {
      text: "Comment s’appelle ton partenaire ?",
      placeholder: "Prénom",
    },
    partnerBirth: {
      text: "Et quelle est la date de naissance de {{partner}} ?",
    },
    sex: {
      text: "Quel sexe figure sur ta pièce d’identité ? L’AVS applique des règles propres aux femmes nées jusqu’en 1969.",
    },
    partnerSex: {
      text: "Et quel sexe figure sur la pièce d’identité de {{partner}} ?",
    },
    canton: {
      text: "Dans quel canton habites-tu ? Les impôts lors du retrait diffèrent d’un canton à l’autre. La commune, nous la demanderons plus tard, quand il sera question des impôts.",
      placeholder: "Choisir le canton",
    },
    work: {
      text: "Comment travailles-tu aujourd’hui ? Cela détermine si et comment tu es affilié à une caisse de pension.",
    },
    pensum: { text: "À quel taux d’occupation ?" },
    work2: { text: "Et comment travaille {{partner}} ?" },
    pensum2: { text: "À quel taux d’occupation ?" },
    when: {
      text: "Quand aimerais-tu arrêter de travailler, {{name}} ? Une idée approximative suffit, tu peux la modifier à tout moment.",
      textIdle:
        "Quand aimerais-tu toucher ta rente AVS, {{name}} ? Une idée approximative suffit, tu peux la modifier à tout moment.",
    },
    when2: {
      text: "Et {{partner}} ?",
      textIdle: "Et {{partner}} : quand la rente AVS doit-elle commencer ?",
      textWork:
        "Et {{partner}} : quand l’activité lucrative doit-elle prendre fin ?",
    },
    inventory: {
      text: "Quelle prévoyance et quelle fortune as-tu ? Il suffit de cocher, les montants viendront plus tard.",
      textPair:
        "Quelle prévoyance et quelle fortune avez-vous ? La prévoyance appartient toujours à une personne, je pose donc la question pour chacun de vous. Il suffit de cocher, les montants viendront plus tard.",
      none: "Rien de tout cela",
    },
    docs: {
      text: "Quels documents as-tu déjà sous la main ? Ce qui manque va sur ta liste, tu n’as rien à téléverser maintenant.",
      textPair:
        "Quels documents avez-vous déjà sous la main ? Ce qui manque va sur ta liste, tu n’as rien à téléverser maintenant.",
      none: "Aucun pour l’instant",
    },
    concerns: {
      text: "Pour finir : qu’est-ce qui te préoccupe le plus ? Nous commencerons par là.",
      none: "Rien de particulier",
    },
  },
  date: {
    day: "Jour",
    month: "Mois",
    year: "Année",
    dd: "JJ",
    mm: "MM",
    yyyy: "AAAA",
    invalid:
      "Merci d’indiquer le jour, le mois et l’année, par exemple 12 03 1968.",
  },
  opt: {
    sex: { female: "Femme", male: "Homme" },
    household: {
      single: "Seul",
      married: "À deux, mariés",
      registered: "À deux, partenariat enregistré",
      unmarried: "À deux, non mariés",
    },
    work: {
      employed: "Salarié",
      self_employed: "Indépendant",
      both: "Les deux",
      none: "Sans activité lucrative actuellement",
    },
    pensum: {
      "100": "100 %",
      "80-90": "80 à 90 %",
      "50-70": "50 à 70 %",
      "under-50": "Moins de 50 %",
    },
    when: {
      early: "Avant l’âge de référence",
      regular: "À l’âge de référence",
      later: "Plus tard",
      gradual: "Progressivement, avec un taux réduit",
      unknown: "Je ne sais pas encore",
    },
    inventory: {
      pk: "Caisse de pension",
      fz: "Compte de libre passage",
      "3a": "Pilier 3a",
      life: "Assurance-vie",
      home: "Logement en propriété",
      savings: "Épargne et titres",
    },
    docs: {
      pk_statement: "Certificat de prévoyance de la caisse de pension",
      pk_rules: "Règlement de la caisse de pension",
      ahv_account: "Extrait du compte individuel AVS",
      ahv_forecast: "Calcul anticipé de la rente AVS",
      "3a_statements": "Relevés des comptes du pilier 3a",
      tax_return: "Dernière déclaration d’impôts",
    },
    docHints: {
      pk_statement:
        "Ta caisse de pension l’envoie chaque année, souvent aussi sur son portail en ligne.",
      pk_rules:
        "Disponible auprès de ta caisse de pension ou de ton employeur.",
      ahv_account: "À commander auprès de la caisse de compensation.",
      ahv_forecast: "À commander auprès de la caisse de compensation.",
      "3a_statements": "Auprès de ta banque ou de ton assurance.",
      tax_return: "Dans tes documents fiscaux.",
    },
    concerns: {
      enough: "L’argent suffira-t-il ?",
      form: "Rente ou capital ?",
      early: "Puis-je arrêter plus tôt ?",
      taxes: "Impôts lors du retrait",
      partner: "Mon partenaire est-il protégé ?",
      deadlines: "Quels délais dois-je respecter ?",
    },
    canton: {
      AG: "Argovie",
      AI: "Appenzell Rhodes-Intérieures",
      AR: "Appenzell Rhodes-Extérieures",
      BE: "Berne",
      BL: "Bâle-Campagne",
      BS: "Bâle-Ville",
      FR: "Fribourg",
      GE: "Genève",
      GL: "Glaris",
      GR: "Grisons",
      JU: "Jura",
      LU: "Lucerne",
      NE: "Neuchâtel",
      NW: "Nidwald",
      OW: "Obwald",
      SG: "Saint-Gall",
      SH: "Schaffhouse",
      SO: "Soleure",
      SZ: "Schwytz",
      TG: "Thurgovie",
      TI: "Tessin",
      UR: "Uri",
      VD: "Vaud",
      VS: "Valais",
      ZG: "Zoug",
      ZH: "Zurich",
    },
  },
  short: {
    single: "seul",
    paired: "à deux",
    pairedWith: "à deux, avec {{partner}}",
    pension: "{{answer}} (rente AVS)",
    ticked: "{{n}} cochés",
    docs: "{{n}} sur {{total}} disponibles",
    topics_one: "{{count}} sujet",
    topics_other: "{{count}} sujets",
  },
  overview: {
    kicker: "Ta situation",
    title: "Voici ce que nous savons, {{name}}.",
    complete:
      "Ta situation est saisie et tous les documents sont là. La prochaine étape sera d’en saisir les chiffres.",
    missing_one:
      "Ta situation est saisie. Pour les calculs, il manque encore un document. Tu peux te le procurer tranquillement, rien ne se perd ici.",
    missing_other:
      "Ta situation est saisie. Pour les calculs, il manque encore {{count}} documents. Tu peux te les procurer tranquillement, rien ne se perd ici.",
    answers: "Tes informations",
    docs: "Tes documents",
    present: "Disponible",
    absent: "Manque encore.",
    concerns: "Ce qui te préoccupe",
    topics: "Sujets possibles",
    need: "Il nous faut encore :",
    ready: "Tous les documents nécessaires sont là.",
    compare: "Vers la comparaison",
  },
  pension: {
    kicker: "Prévoyance",
    title: "Rente ou capital ?",
    intro:
      "La caisse de pension verse l’avoir de vieillesse sous forme de rente, de capital ou des deux. Voici les trois voies côte à côte, avec les chiffres de ton certificat de prévoyance. Tous les montants sont avant impôts.",
    figures: "Chiffres du certificat de prévoyance",
    figuresHint:
      "Le certificat indique les prestations prévisibles pour un âge donné. Prends les trois chiffres qui se rapportent au même âge.",
    age: "Âge auquel se rapportent les chiffres",
    capital: "Avoir de vieillesse prévisible, en francs",
    yearly: "Rente de vieillesse prévisible par an, en francs",
    rate: "Taux de conversion d’après ces chiffres : {{rate}}",
    invalid: {
      age: "Un âge entre {{min}} et {{max}}.",
      amount:
        "Un montant en francs entiers. La rente annuelle ne peut pas dépasser l’avoir.",
      ret: "Un rendement entre 0 et 10 pour cent.",
    },
    assumptions: "Tes hypothèses",
    share: "Part de capital dans la voie mixte",
    shareValue: "{{share}} % de capital",
    ret: "Rendement du capital retiré, en pour cent par an",
    retHint:
      "Ce que tu supposes gagner par an avec le capital retiré, après frais. Avec 0, il reste tel quel.",
    variants: "Les trois voies",
    empty:
      "Dès que l’âge, l’avoir et la rente sont saisis, la comparaison s’affiche ici.",
    failed: "La comparaison n’a pas pu être chargée.",
    allPension: "Tout en rente",
    mix: "Mixte, {{share}} % de capital",
    allCapital: "Tout en capital",
    perYear: "Rente par an",
    once: "Capital, une fois",
    lasts: "Le capital suffit jusqu’à l’âge de (inclus)",
    forever: "sans limite",
    none: "–",
    household: "Ménage au total",
    method:
      "« Le capital suffit jusqu’à » signifie : chaque année, on retire du capital autant que la rente à laquelle on renonce pour lui, et le reste rapporte le rendement supposé. Le renchérissement et les impôts ne sont pas pris en compte.",
    notes: "Bon à savoir",
    noteQuarter:
      "La loi te donne le droit de retirer sous forme de capital un quart de l’avoir de vieillesse qui détermine ta prestation de vieillesse selon la LPP. Le règlement de ta caisse de pension dit si davantage est possible.",
    noteDeadline:
      "Le règlement peut prévoir un délai dans lequel le retrait en capital doit être annoncé.",
    noteConsent:
      "Pour une personne mariée ou liée par un partenariat enregistré, le versement en capital exige le consentement écrit du conjoint ou du partenaire.",
    source: "Source : LPP art. 37 et 37a, état au 1er janvier 2025.",
  },
} satisfies Catalog;
