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
    draft:
      "Sans compte, tes réponses restent dans ce navigateur ; elles ne sont enregistrées qu’avec un compte.",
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
    expired: "Tu n’es plus connecté. Connecte-toi à nouveau.",
    noSession:
      "La connexion a réussi, mais ton navigateur ne l’a pas conservée. À cette adresse, cela ne fonctionne qu’en HTTPS.",
    failed: "Cela n’a pas fonctionné. Réessaie, s’il te plaît.",
  },
  account: {
    signIn: "Se connecter",
    signOut: "Se déconnecter",
    email: "Adresse e-mail",
    password: "Mot de passe",
    newPassword: "Nouveau mot de passe",
    repeat: "Répéter le mot de passe",
    current: "Mot de passe actuel",
    code: "Code de récupération",
    passwordRule: "Au moins 10 caractères.",
    register: {
      lead: "C’était la dernière question. Merci, {{name}}.",
      why: "Jusqu’ici, tes réponses ne sont que dans ce navigateur. Crée maintenant un compte : elles restent alors enregistrées, et tu retrouves ta situation depuis n’importe quel appareil.",
      noMail:
        "L’adresse est ton identifiant. fyrabig ne t’envoie jamais d’e-mail.",
      go: "Créer le compte",
    },
    recoveryCode: {
      title: "Ton code de récupération",
      renewed:
        "Ton mot de passe est modifié. L’ancien code n’est plus valable, voici le nouveau.",
      requested: "L’ancien code n’est plus valable, voici le nouveau.",
      text: "Avec ce code, tu définis un nouveau mot de passe si tu oublies le tien. Il n’y a pas d’autre moyen de revenir dans ton compte : fyrabig n’envoie pas d’e-mails.",
      once: "Il n’est affiché que cette seule fois. Note-le ou range-le dans ton gestionnaire de mots de passe.",
      go: "Je l’ai noté",
    },
    login: {
      title: "Se connecter",
      forgot: "Mot de passe oublié ?",
      fresh: "Pas encore de compte ?",
      start: "Répondre d’abord à quelques questions",
    },
    recover: {
      title: "Définir un nouveau mot de passe",
      text: "Il te faut ton code de récupération : le dernier que tu as noté.",
      go: "Définir le mot de passe",
      back: "Retour à la connexion",
    },
    manage: {
      title: "Compte",
      as: "Tu es connecté en tant que {{email}}.",
      back: "Retour à tes données",
      change: "Modifier le mot de passe",
      changed:
        "Ton mot de passe est modifié. Tu es maintenant déconnecté sur les autres appareils.",
      code: "Code de récupération",
      codeText:
        "Si tu n’as plus le code, crées-en un nouveau ici. L’ancien ne sera plus valable.",
      codePassword: "Mot de passe pour le nouveau code",
      codeGo: "Créer un nouveau code",
      everywhere: "Se déconnecter partout",
      everywhereText:
        "Te déconnecte sur tous les appareils, celui-ci aussi. « Se déconnecter » au bas de la page ne vaut que pour ce navigateur.",
      everywhereGo: "Se déconnecter sur tous les appareils",
      remove: "Supprimer le compte",
      removeText:
        "Supprime ton compte et toutes les données qu’il contient. C’est irréversible.",
      removePassword: "Mot de passe pour confirmer",
      removeGo: "Supprimer le compte et toutes les données",
    },
    err: {
      email: "Ce n’est pas une adresse e-mail.",
      short: "Le mot de passe doit compter au moins 10 caractères.",
      long: "Le mot de passe est trop long.",
      mismatch: "Les deux mots de passe ne correspondent pas.",
      invalid: "Cette saisie n’a pas été acceptée. Vérifie-la, s’il te plaît.",
      taken: "Il existe déjà un compte pour cette adresse.",
      draft:
        "Tes réponses de l’entretien n’ont pas été acceptées. Recommence l’entretien, en bas de la page.",
      credentials: "L’adresse e-mail ou le mot de passe est incorrect.",
      code: "L’adresse e-mail ou le code est incorrect.",
      wrong: "Le mot de passe est incorrect.",
      throttled: "Trop de tentatives. Attends un instant, puis réessaie.",
      closed: "Il n’est pas possible de créer de nouveaux comptes ici.",
      failed: "Cela n’a pas fonctionné. Réessaie, s’il te plaît.",
    },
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
    time: "Ce sont quelques questions courtes, il faut environ deux minutes. Tu peux arrêter à tout moment : tes réponses sont enregistrées, et la prochaine fois nous reprenons exactement à cet endroit.",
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
    fresh: "Quelques questions courtes",
    freshRest: "environ deux minutes",
    count: "Étape {{n}} sur {{total}}",
    rest2: "encore deux minutes environ",
    rest1: "encore une minute environ",
    rest0: "presque terminé",
    editing: "Modifier une réponse",
    editingRest: "les autres réponses restent",
    all: "Toutes les questions ont une réponse",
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
  tabs: { ahv: "AVS", pension: "Caisse de pension" },
  ahv: {
    kicker: "Prévoyance",
    title: "AVS : plus tôt ou plus tard ?",
    intro:
      "La rente de vieillesse de l’AVS commence à l’âge de référence. Tu peux l’anticiper de deux ans au plus, elle est alors plus basse, ou l’ajourner d’un à cinq ans, elle est alors plus élevée. Les trois moments sont ici côte à côte. Tous les montants s’entendent avant impôts.",
    figures: "Montant du calcul anticipé de la rente",
    figuresHint:
      "Sur demande, la caisse de compensation calcule à combien s’élèvera probablement ta rente de vieillesse à l’âge de référence. Reporte la rente mensuelle telle qu’elle y figure.",
    pension: "Rente de vieillesse par mois à l’âge de référence, en francs",
    early: "« Plus tôt » signifie : autant de mois avant l’âge de référence",
    late: "« Plus tard » signifie : autant de mois après l’âge de référence",
    reference: "Âge de référence : {{age}}. La rente commence en {{from}}.",
    invalid: {
      pension: "Un montant par mois en francs entiers, au plus {{max}}.",
      months: "Un nombre entre {{min}} et {{max}}.",
    },
    transition:
      "Les femmes nées de 1961 à 1969 ont leurs propres taux de réduction en cas d’anticipation et, sans anticipation, un supplément de rente. Les deux dépendent du revenu et ne sont pas encore calculés ici : tu ne vois que la rente à l’âge de référence.",
    former:
      "Pour les femmes nées jusqu’en 1960, l’âge de référence est de 64 ans selon l’ancien droit. L’anticipation et l’ajournement ne sont pas calculés dans ce cas.",
    variants: "Les trois moments",
    empty:
      "Dès que la rente mensuelle est saisie, les moments figurent ici côte à côte.",
    failed: "Le calcul n’a pas pu être chargé.",
    kind: {
      early: "Plus tôt",
      reference: "À l’âge de référence",
      late: "Plus tard",
    },
    from: "Rente dès",
    atAge: "Âge {{age}}",
    age: "{{years}}",
    ageMonths_one: "{{years}} ans et {{count}} mois",
    ageMonths_other: "{{years}} ans et {{count}} mois",
    reduction: "Réduction",
    supplement: "Supplément",
    monthly: "Rente par mois",
    yearly: "Rente par an, avec la 13e rente",
    even: "Point de rattrapage",
    use: "Prendre pour la somme",
    used: "Choisi pour la somme",
    method:
      "Point de rattrapage : l’âge à partir duquel la rente touchée plus tard a versé davantage au total que celle touchée plus tôt. La comparaison se fait chaque fois avec la rente à l’âge de référence. Sont comptées les rentes mensuelles, sans renchérissement, intérêts ni impôts.",
    sum: "Additionné",
    sumEmpty:
      "Dès que la rente mensuelle est saisie pour tous, la somme figure ici.",
    sumHint: "Avec le moment que tu as choisi ci-dessus.",
    sumHintPair:
      "Avec le moment que vous avez choisi ci-dessus pour chacun. Le tableau montre à partir de quand quelque chose change.",
    together: "Ensemble par mois",
    capped:
      "Les deux rentes d’un couple marié s’élèvent ensemble à {{ceiling}} par mois au plus (plafonnement, état {{year}}). Dès que les deux ont atteint l’âge de référence ou anticipent leur rente, les deux rentes sont réduites en proportion, même si l’un ajourne la sienne. Le supplément d’ajournement s’ajoute ensuite, la réduction pour anticipation est déduite ensuite.",
    uncapped:
      "Vos deux rentes restent ensemble en dessous de la limite de {{ceiling}} par mois à partir de laquelle les rentes d’un couple marié sont réduites (plafonnement, état {{year}}).",
    sumAhv: "AVS par an, avec la 13e rente",
    sumFund: "Caisse de pension par an, voie mixte",
    sumTotal: "Ensemble par an",
    fundMissing:
      "La rente de la caisse de pension s’y ajoute dès que les chiffres sont saisis sous « Caisse de pension ».",
    notes: "Bon à savoir",
    noteEarly:
      "Jusqu’à l’âge de référence, la rente anticipée est le plus souvent un peu plus basse que celle indiquée ici : comme des années de cotisation manquent encore, l’AVS verse une rente partielle durant cette période. À l’âge de référence, la rente est recalculée. Demande un calcul anticipé propre à l’anticipation.",
    noteContrib:
      "Qui anticipe sa rente continue de payer des cotisations AVS jusqu’à l’âge de référence.",
    noteDefer:
      "L’ajournement doit être annoncé au plus tard un an après l’âge de référence. Ensuite, tu peux demander la rente pour n’importe quel mois ; tu ne fixes pas de durée à l’avance.",
    noteLow:
      "Pour les revenus moyens bas, la loi prévoit des taux de réduction plus faibles en cas d’anticipation. Il n’en est pas tenu compte ici.",
    noteCouple:
      "Dès que les deux conjoints ont atteint l’âge de référence, l’AVS partage par moitié les revenus des années de mariage et recalcule les deux rentes. Prends donc les montants que le calcul anticipé indique pour cette période. Si la durée de cotisation est incomplète, la limite du plafonnement est plus basse ; il n’en est pas tenu compte ici.",
    noteTransition:
      "Le supplément de rente pour les femmes nées de 1961 à 1969 s’ajoute à la rente et n’est pas plafonné. Il n’est pas compris dans les chiffres présentés ici.",
    noteRates:
      "Les taux de réduction et d’augmentation sont ceux en vigueur aujourd’hui. Le Conseil fédéral les réexamine au moins tous les dix ans et peut les fixer à nouveau : pour qui ne touche sa rente que dans quelques années, d’autres taux peuvent s’appliquer.",
    aboveMaximum:
      "C’est plus que la rente de vieillesse la plus élevée, {{max}} par mois (état {{year}}). Il s’agit de la rente d’une seule personne, sans supplément d’ajournement.",
    source:
      "Sources : LAVS art. 21, 34, 34ter, 35, 39, 40 et 40a, RAVS art. 55ter et 56bis, mémentos 3.01 et 3.04 de l’AVS/AI. Montants : état {{year}}.",
  },
  taxes: {
    kicker: "Impôts",
    title: "Que coûte le retrait en capital ?",
    intro:
      "Qui retire en capital un avoir de la caisse de pension, d’un compte de libre passage ou du pilier 3a paie une fois un impôt dessus : à la Confédération, au canton, à la commune et à l’Église, séparément des autres revenus. Ce qui est versé la même année est additionné. Ici, ton plan figure à côté du retrait de tout la même année.",
    introOnly:
      "Qui retire en capital un avoir de la caisse de pension, d’un compte de libre passage ou du pilier 3a paie une fois un impôt dessus : à la Confédération, au canton et à la commune, séparément des autres revenus. Ce qui est versé la même année est additionné. Ici, ton plan figure à côté du retrait de tout la même année.",
    where: "Domicile et confession",
    whereHint:
      "Tu habites dans le canton de {{canton}}. La commune détermine le coefficient d’impôt, la confession l’impôt ecclésiastique.",
    whereOnly: "Domicile",
    whereOnlyHint:
      "Tu habites dans le canton de {{canton}}. La commune détermine le coefficient d’impôt. Il n’y a pas d’impôt ecclésiastique dans ce canton.",
    municipality: "Commune de domicile",
    confession: "Confession",
    confessionOf: "Confession de {{name}}",
    children: "Enfants dans le ménage",
    childrenOf: "Enfants dans le ménage de {{name}}",
    childrenHint:
      "Les enfants dans le ménage déterminent le barème si tu es imposé seul. C’est l’année du retrait qui compte, pas aujourd’hui.",
    childrenBoth:
      "Pour des enfants communs, le barème plus favorable ne vaut que pour l’un de vous.",
    childrenNo: "Non",
    childrenYes: "Oui, assure l’essentiel de l’entretien",
    noteParent:
      "Qui est imposé seul, fait ménage commun avec des enfants et assure l’essentiel de leur entretien paie selon le barème des couples mariés. Pour chaque enfant, cela ne vaut que pour un seul parent.",
    noteParentVaud:
      "Qui est imposé seul, fait ménage commun avec des enfants et assure l’essentiel de leur entretien paie l’impôt fédéral selon le barème des couples mariés. Le canton de Vaud ne le prévoit pas pour les retraits en capital.",
    noteParentOneRate:
      "Qui est imposé seul, fait ménage commun avec des enfants et assure l’essentiel de leur entretien paie l’impôt fédéral selon le barème des couples mariés. Le canton de {{canton}} impose les retraits en capital au même taux pour tous.",
    noteAge:
      "Le Tessin convertit un retrait en capital en rente selon l’âge et le sexe et l’impose au taux de cette rente, au moins 2 et au plus 3 pour cent. L’âge est l’année du versement moins l’année de naissance.",
    noteThurgau:
      "En Thurgovie, les communes scolaires et paroissiales ne coïncident pas avec les communes politiques. Le calcul utilise le coefficient total que le canton indique pour la commune : celui des parties les plus peuplées. Selon la partie de commune, l’impôt s’en écarte.",
    choose: "À choisir",
    confessions: {
      reformed: "Évangélique réformée",
      catholic: "Catholique romaine",
      christ_catholic: "Catholique chrétienne",
      none: "Autre ou aucune",
    },
    assets: "Avoirs et année du retrait",
    assetsHint:
      "Saisis séparément chaque avoir que tu veux retirer en capital, avec l’année du versement. Déplace les années et regarde ce qui change.",
    asset: "Avoir {{n}}",
    kind: "Type",
    kinds: {
      pk: "Caisse de pension",
      fz: "Libre passage",
      "3a": "Pilier 3a",
    },
    label: "Désignation (facultatif)",
    amount: "Montant, en francs",
    year: "Année du versement",
    invalidYear: "Indique une année entre {{min}} et {{max}}.",
    add: "Ajouter un avoir",
    remove: "Supprimer",
    takeOver: "Reprendre le capital de « Rente ou capital » : {{amount}}",
    compare: "Les deux voies côte à côte",
    plan: "Ton plan",
    together: "Tout la même année",
    sum: "Toutes les années",
    drawn: "Retrait",
    federal: "Confédération",
    canton: "Canton",
    municipal: "Commune",
    church: "Église",
    total: "Impôts",
    open: "encore ouvert",
    same: "Ton plan retire tout la même année : il n’y a pas de différence.",
    equal:
      "Ton plan coûte autant d’impôts que le retrait de tout la même année.",
    noDirectory: "Les communes n’ont pas pu être chargées.",
    less: "Ton plan coûte {{amount}} d’impôts de moins que le retrait de tout la même année.",
    more: "Ton plan coûte {{amount}} d’impôts de plus que le retrait de tout la même année.",
    empty:
      "Dès qu’un avoir a un montant et une année, les impôts figurent ici.",
    failed: "Les impôts n’ont pas pu être calculés.",
    noCanton:
      "Le barème du canton de {{canton}} n’est pas encore enregistré. Seul l’impôt fédéral est calculé pour l’instant ; canton, commune et Église s’y ajoutent et forment en général la plus grande part.",
    noMunicipality:
      "Sans commune de domicile, les impôts de la commune et de l’Église manquent dans les totaux.",
    noCommune:
      "Sans commune de domicile, l’impôt communal manque dans les totaux.",
    noConfession:
      "Tant qu’une confession manque, l’impôt ecclésiastique n’est pas complet dans les totaux.",
    unrecorded:
      "La manière dont l’Église de la confession choisie impose un retrait en capital n’est pas encore saisie ici. L’impôt ecclésiastique manque dans les totaux.",
    needsBirth:
      "Le Tessin convertit un retrait en capital en rente selon l’âge et le sexe. Sans la date de naissance et le sexe de l’entretien, seul l’impôt fédéral est calculé.",
    notes: "Bon à savoir",
    noteYear:
      "Tous les retraits en capital de la même année sont additionnés et imposés ensemble. Plus la somme est élevée, plus le taux l’est.",
    noteYearJoint:
      "Tous les retraits en capital de la même année sont additionnés et imposés ensemble, pour les couples mariés et les partenaires enregistrés ceux des deux. Plus la somme est élevée, plus le taux l’est.",
    noteYearApart:
      "Tous les retraits en capital de la même année sont additionnés et imposés ensemble. La Confédération additionne ceux des deux conjoints ou partenaires enregistrés ; le canton de {{canton}} impose les retraits de chaque personne séparément. Plus la somme est élevée, plus le taux l’est.",
    noteToday:
      "Le calcul utilise les barèmes et les coefficients d’aujourd’hui, aussi pour les années à venir. Les deux changent d’année en année.",
    noteVaries:
      "Dans ta commune, les coefficients diffèrent selon le quartier. Le calcul utilise le premier que cite la liste officielle.",
    noteFractions:
      "Dans ta commune, les fractions de commune prélèvent leur propre impôt. Le calcul utilise le coefficient que la liste officielle donne pour la commune ; selon la fraction, l’impôt s’en écarte.",
    noteEstimate:
      "C’est une estimation. Seule la taxation de l’administration fiscale fait foi ; ton institution de prévoyance décide si un retrait en plusieurs parts est possible.",
    source: "Sources : LIFD art. 36 et 38, barème {{year}}.",
    sourceCanton: {
      AG: "Loi fiscale du canton d’Argovie §§ 43 et 45, barème {{year}}.",
      AR: "Loi fiscale du canton d’Appenzell Rhodes-Extérieures art. 41, barème {{year}}.",
      BE: "Loi sur les impôts du canton de Berne art. 44, barème {{year}}.",
      BL: "Loi fiscale du canton de Bâle-Campagne § 36, barème {{year}}.",
      BS: "Loi fiscale du canton de Bâle-Ville §§ 39 et 228, barème {{year}}.",
      GE: "Loi sur l’imposition des personnes physiques du canton de Genève (LIPP) art. 41 et 45, barème {{year}}.",
      FR: "Loi sur les impôts cantonaux directs du canton de Fribourg (LICD) art. 39, barème {{year}}.",
      GL: "Loi fiscale du canton de Glaris art. 36, état {{year}}.",
      GR: "Loi fiscale du canton des Grisons art. 39 et 40a, barème {{year}} ; montants adaptés au renchérissement selon la Feuille cantonale de l’Administration fédérale des contributions.",
      JU: "Loi d’impôt du canton du Jura (LI) art. 37, barème {{year}}.",
      LU: "Loi fiscale du canton de Lucerne §§ 58 et 259f, barème {{year}}.",
      NE: "Loi sur les contributions directes du canton de Neuchâtel (LCdir) art. 40bquater et 42, barème {{year}}.",
      NW: "Loi fiscale du canton de Nidwald art. 40 et 42, barème {{year}}.",
      OW: "Loi fiscale du canton d’Obwald art. 38 et 40, état {{year}}.",
      SG: "Loi fiscale du canton de Saint-Gall art. 52, état {{year}}.",
      SH: "Loi fiscale du canton de Schaffhouse art. 38 et 40, barème {{year}}.",
      SO: "Loi fiscale du canton de Soleure §§ 44 et 47, barème {{year}}.",
      TG: "Loi fiscale du canton de Thurgovie § 39, état {{year}}.",
      TI: "Loi fiscale du canton du Tessin (LT) art. 35 et 38, barème {{year}} ; conversion en rente selon la table de l’AFC (circulaire 3/2009 de l’administration fiscale tessinoise).",
      UR: "Loi sur les impôts directs du canton d’Uri art. 45, état {{year}}.",
      VD: "Loi sur les impôts directs cantonaux du canton de Vaud (LI) art. 47 et 49, barème {{year}}.",
      ZH: "Loi fiscale du canton de Zurich §§ 35 et 37, barème {{year}}.",
    },
    sourceMultipliers: {
      AG: "Coefficients {{year}} : Administration fiscale du canton d’Argovie.",
      AR: "Coefficients {{year}} : Administration fiscale du canton d’Appenzell Rhodes-Extérieures.",
      BE: "Quotités d’impôt {{year}} : Intendance des impôts du canton de Berne.",
      BL: "Quotités d’impôt {{year}} : Office de statistique du canton de Bâle-Campagne.",
      BS: "Coefficients {{year}} de Riehen et Bettingen : Administration fiscale de Bâle-Ville. La ville de Bâle ne perçoit pas d’impôt communal.",
      GE: "Centimes additionnels communaux {{year}} : canton de Genève, Service des affaires communales.",
      FR: "Coefficients communaux {{year}} : canton de Fribourg, Service des communes ; coefficients des paroisses : open data du canton de Fribourg.",
      GL: "Impôts communaux et ecclésiastiques {{year}} : Administration fiscale du canton de Glaris.",
      GR: "Coefficients communaux {{year}} : Administration fiscale du canton des Grisons.",
      JU: "Quotités d’impôt {{year}} des communes et taux d’impôt de l’Église : canton du Jura, Service des contributions.",
      LU: "Unités d’impôt {{year}} : Service des contributions du canton de Lucerne.",
      NE: "Coefficients communaux {{year}} : canton de Neuchâtel, Service des contributions.",
      NW: "Coefficients {{year}}, rabais déduits : Administration fiscale du canton de Nidwald.",
      OW: "Coefficients {{year}} : Administration fiscale du canton d’Obwald.",
      SG: "Coefficients {{year}} : Administration fiscale du canton de Saint-Gall.",
      SH: "Coefficients {{year}} : Administration fiscale du canton de Schaffhouse.",
      SO: "Coefficients {{year}} : Office des communes du canton de Soleure ; Dornach selon la décision du Conseil d’État du 30 juin 2026.",
      TG: "Coefficients {{year}} : Office de la statistique et des données du canton de Thurgovie.",
      TI: "Coefficients communaux {{year}} : canton du Tessin, Divisione delle contribuzioni.",
      UR: "Coefficients {{year}} : Administration fiscale du canton d’Uri.",
      VD: "Coefficients communaux {{year}} : Statistique Vaud.",
      ZH: "Coefficients {{year}} : Office de statistique du canton de Zurich.",
    },
    sourceDirectory:
      "Communes : répertoire officiel de l’Office fédéral de la statistique, état au {{date}}.",
  },
  deadlines: {
    kicker: "Délais",
    title: "Que faire, et jusqu’à quand",
    intro:
      "Sur le chemin de la retraite, certaines échéances ne se rattrapent pas. Les voici pour toi, calculées à partir de la date de naissance et du moment que tu as choisi pour la rente AVS. Ce que seul le règlement de ta caisse de pension fixe figure sans date.",
    dates: "Tes échéances",
    datesOf: "Échéances de {{name}}",
    draw: {
      early: "Calculé avec la rente AVS avant l’âge de référence.",
      reference: "Calculé avec la rente AVS à l’âge de référence.",
      late: "Calculé avec la rente AVS après l’âge de référence.",
    },
    change: "Changer le moment sur la page AVS",
    fixed:
      "Percevoir plus tôt ou plus tard n’est pas calculé pour cette année de naissance, voir la page AVS.",
    span: "de {{from}} à {{until}}",
    state: {
      over: "passé",
      since: "possible depuis lors",
      reached: "atteint",
    },
    open: "Sans date",
    unknown:
      "Il faut pour cela la date de naissance et le sexe indiqués dans l’entretien.",
    failed: "Les délais n’ont pas pu être chargés.",
    item: {
      ahv_earliest: {
        title: "AVS : anticipation possible au plus tôt dès ce mois",
        text: "La rente de vieillesse peut être anticipée dès 63 ans révolus, pour le début de n’importe quel mois.",
        source: "LAVS art. 40",
      },
      ahv_register: {
        title: "Demander la rente AVS",
        text: "Dépose la demande (formulaire 318.370) auprès de la caisse de compensation : environ trois à quatre mois avant d’atteindre l’âge de référence, en cas d’anticipation avant le début de rente souhaité. Il lui faut du temps pour réunir les documents et calculer la rente.",
        source: "Mémento 3.01 ch. 8, mémento 3.04 ch. 6",
      },
      ahv_apply: {
        title: "Anticipation AVS : dernier jour pour la demande",
        text: "La demande doit être déposée au plus tard le dernier jour de ce mois, et tu dois pouvoir le prouver. Sinon, la rente commence un mois plus tard. L’anticipation ne peut pas être demandée rétroactivement.",
        source: "Mémento 3.04 ch. 6",
      },
      ahv_start: {
        title: "Début de la rente AVS, comme choisi",
        text: "Le premier mois avec rente selon le moment que tu as choisi sur la page AVS.",
        source: "LAVS art. 39 et 40",
      },
      ahv_contributions: {
        title: "Cotisations AVS sans activité jusqu’à la fin de ce mois",
        text: "Qui cesse de travailler avant l’âge de référence paie le cas échéant des cotisations comme personne sans activité lucrative, jusqu’à la fin du mois où il atteint l’âge de référence. Cela vaut aussi avec une rente anticipée.",
        source: "LAVS art. 3, mémento 3.04 ch. 8",
      },
      ahv_reference: {
        title: "Rente AVS à l’âge de référence dès ce mois",
        text: "Le droit à la rente sans réduction ni supplément prend naissance le premier jour du mois qui suit celui où l’âge de référence est atteint.",
        source: "LAVS art. 21",
      },
      ahv_defer: {
        title: "Déclarer l’ajournement AVS au plus tard maintenant",
        text: "Qui veut ajourner sa rente doit le faire valoir au plus tard un an après avoir atteint l’âge de référence : en cochant la rubrique dans le formulaire 318.370. Passé ce délai, la rente est fixée sans supplément.",
        source: "RAVS art. 55quater, mémento 3.04 ch. 18 et 19",
      },
      ahv_call: {
        title: "Demander le versement de la rente AVS ajournée",
        text: "La rente ajournée est versée au plus tôt dès le mois qui suit la demande de versement (formulaire 318.386). Pour le début choisi, la demande doit parvenir à la caisse de compensation au plus tard ce mois-ci.",
        source: "Mémento 3.04 ch. 21",
      },
      ahv_latest: {
        title: "Fin de l’ajournement AVS au plus tard",
        text: "La rente ne peut pas être ajournée plus de cinq ans. Même alors, tu dois en demander le versement par écrit.",
        source: "LAVS art. 39, mémento 3.04 ch. 22",
      },
      fund_earliest: {
        title:
          "Caisse de pension : retraite la plus précoce qu’un règlement peut prévoir",
        text: "Aucun règlement ne peut prévoir la retraite avant 58 ans révolus. Dès 63 ans révolus, l’anticipation est prévue par la loi ; le règlement de ta caisse dit si c’est possible plus tôt chez elle.",
        source: "OPP 2 art. 1i, LPP art. 13",
      },
      fund_latest: {
        title: "Caisse de pension : fin de l’ajournement au plus tard",
        text: "La prestation de vieillesse ne peut être ajournée que tant que tu exerces une activité lucrative, et au plus tard jusqu’à 70 ans révolus.",
        source: "LPP art. 13 et 13b",
      },
      "3a_earliest": {
        title: "Pilier 3a : retrait possible au plus tôt dès ce mois",
        text: "L’avoir peut être versé au plus tôt cinq ans avant l’âge de référence. Avant cela, seulement dans des cas particuliers, par exemple pour un logement en propriété occupé par toi-même.",
        source: "OPP 3 art. 3",
      },
      "3a_due": {
        title: "Le pilier 3a arrive à échéance",
        text: "L’avoir échoit lorsque l’âge de référence est atteint, sauf si tu prouves que tu continues d’exercer une activité lucrative.",
        source: "OPP 3 art. 3",
      },
      "3a_latest": {
        title: "Pilier 3a : fin de l’ajournement au plus tard",
        text: "Qui continue d’exercer une activité lucrative peut ajourner le retrait de cinq ans au plus au-delà de l’âge de référence.",
        source: "OPP 3 art. 3",
      },
      fz_earliest: {
        title: "Libre passage : retrait possible au plus tôt dès ce mois",
        text: "L’avoir d’un compte ou d’une police de libre passage peut être versé au plus tôt cinq ans avant l’âge de référence.",
        source: "OLP art. 16",
      },
      fz_due: {
        title: "Le libre passage arrive à échéance",
        text: "L’avoir échoit lorsque l’âge de référence est atteint, sauf si tu prouves que tu continues d’exercer une activité lucrative.",
        source: "OLP art. 16",
      },
      fz_latest: {
        title: "Libre passage : fin de l’ajournement au plus tard",
        text: "Qui continue d’exercer une activité lucrative peut ajourner le retrait de cinq ans au plus au-delà de l’âge de référence.",
        source: "OLP art. 16",
      },
      ahv_forecast: {
        title: "Demander le calcul anticipé de la rente",
        text: "Il manque encore parmi les documents. La caisse de compensation l’établit sur demande ; sans lui, il manque le chiffre pour la page AVS.",
        source: "Mémento 3.06 ch. 1",
      },
      fund_capital: {
        title: "Caisse de pension : délai pour le retrait en capital",
        text: "Le règlement peut prévoir un délai pour annoncer le retrait en capital. Sa durée ne figure que là : consulte-le ou demande à la caisse.",
        source: "LPP art. 37 al. 4",
      },
      fund_consent: {
        title: "Caisse de pension : consentement écrit du partenaire",
        text: "La caisse ne verse le capital que si le conjoint ou le partenaire enregistré y consent par écrit. La caisse indique sous quelle forme elle exige la signature.",
        source: "LPP art. 37a",
      },
      fz_consent: {
        title: "Libre passage : consentement écrit du partenaire",
        text: "L’avoir n’est versé en capital que si le conjoint ou le partenaire enregistré y consent par écrit.",
        source: "OLP art. 16 al. 3",
      },
    },
    notes: "Bon à savoir",
    noteMonth:
      "Chaque ligne indique un mois. Lorsque le jour compte, le texte le précise.",
    noteRules:
      "Pour la caisse de pension, ce sont les limites de la loi qui figurent ici. Ce que ta caisse admet et les délais qu’elle fixe se trouvent dans son règlement.",
    noteTied:
      "L’âge de référence de la caisse de pension, du pilier 3a et du libre passage est le même que celui de l’AVS.",
    noteMissing:
      "Ne figurent pas ici les délais pour les rachats dans la caisse de pension ni tout ce qui touche aux impôts.",
    source:
      "Sources : LAVS et RAVS, état au 1er janvier 2026 ; LPP, OPP 2 et OPP 3, état au 1er janvier 2025 ; OLP, état au 1er janvier 2024 ; mémentos 3.01, 3.04 et 3.06 de l’AVS/AI, état au 1er janvier 2026.",
  },
} satisfies Catalog;
