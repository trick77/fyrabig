import type { Catalog } from "./de";

// The Swiss terms keep their usual English names: pension fund, pillar 3a,
// vested benefits account. AHV stays AHV: that is what people living here say,
// not the federal English abbreviation OASI.
export const en = {
  title: "fyrabig",
  menu: {
    overview: "Your overview",
    pensions: "Pensions",
    taxes: "Taxes",
    deadlines: "Deadlines",
    talk: "Conversation",
    label: "Main menu",
    language: "Language",
  },
  footer: {
    note: "Your details stay in this installation.",
    draft:
      "Without an account your answers stay in this browser; they are saved only once you have one.",
    reset: "Start over",
    confirm: "Delete all details and start from the beginning?",
    yes: "Yes, delete everything",
    no: "Cancel",
  },
  status: {
    loading: "One moment …",
    loadFailed: "Your details could not be loaded.",
    saveFailed:
      "That could not be saved. Your earlier answers are still there, please try again.",
    refused:
      "This entry was not accepted. Please check it; if it is right, reload the page.",
    conflict:
      "Your details were changed somewhere else in the meantime. You now see the current state; your last entry was not saved.",
    dismiss: "Close message",
    retry: "Try again",
    expired: "You are no longer signed in. Please sign in again.",
    noSession:
      "Signing in worked, but your browser did not keep it. Under this address that takes HTTPS.",
    failed: "That did not work. Please try again.",
  },
  account: {
    signIn: "Sign in",
    signOut: "Sign out",
    email: "Email address",
    password: "Password",
    newPassword: "New password",
    repeat: "Repeat password",
    current: "Current password",
    code: "Recovery code",
    passwordRule: "At least 10 characters.",
    register: {
      lead: "That was the last question. Thank you, {{name}}.",
      why: "So far your answers are in this browser only. Create an account now: then they stay saved, and you reach your overview from any device.",
      noMail:
        "The address is your sign-in name. fyrabig never sends you an email.",
      go: "Create account",
    },
    recoveryCode: {
      title: "Your recovery code",
      renewed:
        "Your password is changed. The previous code no longer works, this is the new one.",
      requested: "The previous code no longer works, this is the new one.",
      text: "With this code you set a new password if you forget yours. There is no other way back into your account: fyrabig sends no emails.",
      once: "It is shown this one time only. Write it down or keep it in your password manager.",
      go: "I have noted it",
    },
    login: {
      title: "Sign in",
      forgot: "Forgot your password?",
      fresh: "No account yet?",
      start: "Answer a few questions first",
    },
    recover: {
      title: "Set a new password",
      text: "You need your recovery code: the last one you noted.",
      go: "Set password",
      back: "Back to sign-in",
    },
    manage: {
      title: "Account",
      as: "You are signed in as {{email}}.",
      back: "Back to your details",
      change: "Change password",
      changed:
        "Your password is changed. You are now signed out on other devices.",
      code: "Recovery code",
      codeText:
        "If you no longer have the code, create a new one here. The previous one stops working.",
      codePassword: "Password for the new code",
      codeGo: "Create a new code",
      everywhere: "Sign out everywhere",
      everywhereText:
        "Signs you out on every device, this one too. “Sign out” at the foot of the page only covers this browser.",
      everywhereGo: "Sign out on all devices",
      remove: "Delete account",
      removeText:
        "Deletes your account and everything in it. This cannot be undone.",
      removePassword: "Password to confirm",
      removeGo: "Delete account and all details",
    },
    err: {
      email: "That is not an email address.",
      short: "The password needs at least 10 characters.",
      long: "The password is too long.",
      mismatch: "The two passwords do not match.",
      invalid: "This entry was not accepted. Please check it.",
      taken: "There is already an account for this address.",
      draft:
        "Your answers from the conversation were not accepted. Please start the conversation over, at the bottom of the page.",
      credentials: "Email address or password is wrong.",
      code: "Email address or code is wrong.",
      wrong: "The password is wrong.",
      throttled: "Too many attempts. Please wait a moment and try again.",
      closed: "New accounts cannot be created here.",
      failed: "That did not work. Please try again.",
    },
  },
  common: {
    next: "Continue",
    change: "change",
    many: "Several possible",
    noneNext: "None of these, continue",
    shared: "Shared",
  },
  intro: {
    lead: "Welcome to fyrabig, the tool for your transition into retirement.",
    why: "Before there is anything to calculate, I need to know your situation: who is planning, when you would like to stop, which pension assets you have and which documents are already there. That shows which questions matter for you and what you are still missing.",
    time: "There are a few short questions, it takes about two minutes. You can stop at any time: your answers are saved, and next time we carry on at exactly this point.",
    before: "So that you do not get stuck halfway, here is what you need:",
    start: "Let’s go",
    now: {
      sub: "Now",
      title: "For this conversation",
      birth: "Your date of birth",
      partner: "If you plan as a couple: the same details for your partner",
      canton: "Your canton of residence",
      when: "A rough idea of when you would like to stop",
      note: "No amounts, no upload. “I don’t know yet” is an answer too.",
    },
    later: {
      sub: "Later",
      title: "For the calculations",
      note: "In the conversation you only tick what you already have. What is missing goes on your list.",
    },
  },
  resume: {
    named: "Welcome back, {{name}}. We were at “{{station}}”.",
    plain: "Welcome back. We were at “{{station}}”.",
  },
  done: {
    text: "That was the last question. Thank you, {{name}}. Your overview is ready, and from now on you will find the menu at the top.",
    go: "See your overview",
  },
  progress: {
    label: "Getting started",
    fresh: "A few short questions",
    freshRest: "about two minutes",
    count: "Step {{n}} of {{total}}",
    rest2: "about two more minutes",
    rest1: "about one more minute",
    rest0: "almost done",
    editing: "Change an answer",
    editingRest: "the other answers stay",
    all: "All questions answered",
    allRest: "You can change every answer.",
    open: "show all",
    close: "close",
  },
  stations: {
    name: "Name",
    birth: "Date of birth",
    household: "Household",
    canton: "Canton of residence",
    work: "Work",
    when: "Timing",
    inventory: "Pensions",
    docs: "Documents",
    concerns: "Concerns",
  },
  q: {
    name: {
      text: "What should I call you?",
      placeholder: "First name or nickname",
      ack: "Thank you, {{name}}.",
    },
    birth: {
      text: "When were you born? Your deadlines will follow from that later.",
    },
    household: {
      text: "Are you planning on your own or as a couple? Depending on marital status, AHV, taxes and the other person’s protection are linked.",
    },
    partnerName: {
      text: "What is your partner’s name?",
      placeholder: "First name",
    },
    partnerBirth: { text: "And when was {{partner}} born?" },
    sex: {
      text: "Which sex is on your identity document? The AHV has rules of its own for women born up to 1969.",
    },
    partnerSex: {
      text: "And which sex is on {{partner}}’s identity document?",
    },
    canton: {
      text: "Which canton do you live in? The tax on withdrawal differs from canton to canton. We will ask for the municipality later, when it comes to taxes.",
      placeholder: "Choose canton",
    },
    work: {
      text: "How do you work today? That decides whether and how you belong to a pension fund.",
    },
    pensum: { text: "At what workload?" },
    work2: { text: "And how does {{partner}} work?" },
    pensum2: { text: "At what workload?" },
    when: {
      text: "When would you like to stop working, {{name}}? A rough idea is enough, you can change it at any time.",
      textIdle:
        "When would you like to draw your AHV pension, {{name}}? A rough idea is enough, you can change it at any time.",
    },
    when2: {
      text: "And {{partner}}?",
      textIdle: "And {{partner}}: when should the AHV pension start?",
      textWork: "And {{partner}}: when should work end?",
    },
    inventory: {
      text: "Which pension assets and which wealth do you have? Just tick, amounts come later.",
      textPair:
        "Which pension assets and which wealth do the two of you have? Pension assets always belong to one person, so I ask for each of you separately. Just tick, amounts come later.",
      none: "None of these",
    },
    docs: {
      text: "Which documents do you already have at hand? What is missing goes on your list, you do not have to upload anything now.",
      textPair:
        "Which documents do the two of you already have at hand? What is missing goes on your list, you do not have to upload anything now.",
      none: "None yet",
    },
    concerns: {
      text: "Finally: what is on your mind most? We will start with that.",
      none: "Nothing in particular",
    },
  },
  date: {
    day: "Day",
    month: "Month",
    year: "Year",
    dd: "DD",
    mm: "MM",
    yyyy: "YYYY",
    invalid: "Please enter day, month and year, for example 12 03 1968.",
  },
  opt: {
    sex: { female: "Woman", male: "Man" },
    household: {
      single: "On my own",
      married: "As a couple, married",
      registered: "As a couple, registered partnership",
      unmarried: "As a couple, not married",
    },
    work: {
      employed: "Employed",
      self_employed: "Self-employed",
      both: "Both",
      none: "Not working at the moment",
    },
    pensum: {
      "100": "100%",
      "80-90": "80 to 90%",
      "50-70": "50 to 70%",
      "under-50": "Less than 50%",
    },
    when: {
      early: "Before the reference age",
      regular: "At the reference age",
      later: "Later",
      gradual: "Step by step, with a reduced workload",
      unknown: "I don’t know yet",
    },
    inventory: {
      pk: "Pension fund",
      fz: "Vested benefits account",
      "3a": "Pillar 3a",
      life: "Life insurance",
      home: "Home ownership",
      savings: "Savings and securities",
    },
    docs: {
      pk_statement: "Pension fund statement",
      pk_rules: "Pension fund regulations",
      ahv_account: "Statement of the individual AHV account",
      ahv_forecast: "AHV pension forecast",
      "3a_statements": "Statements of the pillar 3a accounts",
      tax_return: "Latest tax return",
    },
    docHints: {
      pk_statement:
        "Your pension fund sends it every year, often in its online portal too.",
      pk_rules: "Available from your pension fund or your employer.",
      ahv_account: "You order it from the compensation office.",
      ahv_forecast: "You order it from the compensation office.",
      "3a_statements": "From your bank or insurer.",
      tax_return: "In your tax documents.",
    },
    concerns: {
      enough: "Will the money be enough?",
      form: "Pension or lump sum?",
      early: "Can I stop earlier?",
      taxes: "Tax on withdrawal",
      partner: "Is my partner protected?",
      deadlines: "Which deadlines do I have to meet?",
    },
    canton: {
      AG: "Aargau",
      AI: "Appenzell Innerrhoden",
      AR: "Appenzell Ausserrhoden",
      BE: "Bern",
      BL: "Basel-Landschaft",
      BS: "Basel-Stadt",
      FR: "Fribourg",
      GE: "Geneva",
      GL: "Glarus",
      GR: "Graubünden",
      JU: "Jura",
      LU: "Lucerne",
      NE: "Neuchâtel",
      NW: "Nidwalden",
      OW: "Obwalden",
      SG: "St. Gallen",
      SH: "Schaffhausen",
      SO: "Solothurn",
      SZ: "Schwyz",
      TG: "Thurgau",
      TI: "Ticino",
      UR: "Uri",
      VD: "Vaud",
      VS: "Valais",
      ZG: "Zug",
      ZH: "Zurich",
    },
  },
  short: {
    single: "on my own",
    paired: "as a couple",
    pairedWith: "as a couple, with {{partner}}",
    pension: "{{answer}} (AHV pension)",
    ticked: "{{n}} ticked",
    docs: "{{n}} of {{total}} at hand",
    topics_one: "{{count}} topic",
    topics_other: "{{count}} topics",
  },
  overview: {
    kicker: "Your overview",
    title: "This is what we know, {{name}}.",
    complete:
      "Your situation is recorded and all documents are there. Next we record the figures from them.",
    missing_one:
      "Your situation is recorded. For the calculations one document is still missing. Take your time getting it, nothing gets lost here.",
    missing_other:
      "Your situation is recorded. For the calculations {{count}} documents are still missing. Take your time getting them, nothing gets lost here.",
    answers: "Your details",
    docs: "Your documents",
    present: "At hand",
    absent: "Still missing.",
    concerns: "What is on your mind",
    topics: "Possible topics",
    need: "For this we still need:",
    ready: "All documents for this are there.",
    compare: "To the comparison",
  },
  pension: {
    kicker: "Pensions",
    title: "Pension or capital?",
    intro:
      "The pension fund pays out the retirement savings as a pension, as capital or as a mix. Here are the three ways side by side, with the figures from your pension fund statement. All amounts are before taxes.",
    figures: "Figures from the pension fund statement",
    figuresHint:
      "The statement gives the projected benefits for a certain age. Take the three figures that belong to the same age.",
    age: "Age the figures apply to",
    capital: "Projected retirement savings, in francs",
    yearly: "Projected retirement pension per year, in francs",
    rate: "Conversion rate according to these figures: {{rate}}",
    invalid: {
      age: "An age between {{min}} and {{max}}.",
      amount:
        "An amount in whole francs. The yearly pension cannot be higher than the savings.",
      ret: "A return between 0 and 10 percent.",
    },
    assumptions: "Your assumptions",
    share: "Share of capital in the mixed way",
    shareValue: "{{share}} % capital",
    ret: "Return on the capital drawn, in percent per year",
    retHint:
      "What you assume to earn per year on the capital drawn, after costs. With 0 it stays as it is.",
    variants: "The three ways",
    empty:
      "As soon as age, savings and pension are entered, the comparison appears here.",
    failed: "The comparison could not be loaded.",
    allPension: "All as a pension",
    mix: "Mixed, {{share}} % capital",
    allCapital: "All as capital",
    perYear: "Pension per year",
    once: "Capital, once",
    lasts: "Capital lasts up to and including age",
    forever: "without limit",
    none: "–",
    household: "Household in total",
    method:
      "“Capital lasts up to” means: each year as much is taken out of the capital as is given up in pension for it, and the rest earns the assumed return. Inflation and taxes are not taken into account.",
    notes: "Good to know",
    noteQuarter:
      "The law gives you the right to draw a quarter of the retirement savings that determine your retirement benefit under the BVG as capital. Your pension fund’s regulations say whether more is possible.",
    noteDeadline:
      "The regulations may set a deadline by which drawing capital has to be announced.",
    noteConsent:
      "Someone married or in a registered partnership needs the written consent of the spouse or partner for a payout as capital.",
    source: "Source: BVG art. 37 and 37a, as of 1 January 2025.",
  },
  tabs: { ahv: "AHV", pension: "Pension fund" },
  ahv: {
    kicker: "Pensions",
    title: "AHV: earlier or later?",
    intro:
      "The AHV retirement pension starts at the reference age. You can draw it up to two years earlier, then it is lower, or defer it by one to five years, then it is higher. Here the three times stand side by side. All amounts are before taxes.",
    figures: "Figure from the pension forecast",
    figuresHint:
      "On request, the compensation office works out how high your retirement pension will probably be at the reference age. Enter the monthly pension as it is stated there.",
    pension: "Retirement pension per month at the reference age, in francs",
    early: "“Earlier” means: this many months before the reference age",
    late: "“Later” means: this many months after the reference age",
    reference: "Reference age: {{age}}. The pension starts in {{from}}.",
    invalid: {
      pension: "An amount per month in whole francs, at most {{max}}.",
      months: "A number between {{min}} and {{max}}.",
    },
    transition:
      "Women born from 1961 to 1969 have reduction rates of their own when drawing early and, when not, a pension supplement. Both depend on income and are not worked out here yet: you only see the pension at the reference age.",
    former:
      "For women born up to 1960 the reference age is 64 under the former law. Drawing earlier or later is not worked out for it.",
    variants: "The three times",
    empty:
      "As soon as the monthly pension is entered, the times stand here side by side.",
    failed: "The calculation could not be loaded.",
    kind: {
      early: "Earlier",
      reference: "At the reference age",
      late: "Later",
    },
    from: "Pension from",
    atAge: "Age {{age}}",
    age: "{{years}}",
    ageMonths_one: "{{years}} years and {{count}} month",
    ageMonths_other: "{{years}} years and {{count}} months",
    reduction: "Reduction",
    supplement: "Supplement",
    monthly: "Pension per month",
    yearly: "Pension per year, with the 13th pension",
    even: "Catch-up point",
    use: "Take for the sum",
    used: "Chosen for the sum",
    method:
      "Catch-up point: the age from which the pension drawn later has paid more in total than the one drawn earlier. The comparison is always with the pension at the reference age. Counted are the monthly pensions, without inflation, interest or taxes.",
    sum: "Added up",
    sumEmpty:
      "As soon as the monthly pension is entered for everyone, the sum stands here.",
    sumHint: "With the time you chose above.",
    sumHintPair:
      "With the time you chose above for each of you. The table shows from when something changes.",
    together: "Together per month",
    capped:
      "The two pensions of a married couple come to at most {{ceiling}} per month together (ceiling, as of {{year}}). As soon as both have reached the reference age or draw early, both are reduced in proportion, even if one of them defers. The supplement for deferring is added after that, the reduction for drawing early taken off after that.",
    uncapped:
      "Your two pensions together stay below the limit of {{ceiling}} per month from which a married couple’s pensions are reduced (ceiling, as of {{year}}).",
    sumAhv: "AHV per year, with the 13th pension",
    sumFund: "Pension fund per year, mixed way",
    sumTotal: "Together per year",
    fundMissing:
      "The pension fund’s pension is added as soon as the figures are entered under “Pension fund”.",
    notes: "Good to know",
    noteEarly:
      "Until the reference age, the pension drawn early is usually a little lower than shown here: as contribution years are still missing, the AHV pays a partial pension during that time. At the reference age the pension is worked out anew. Ask for a forecast of its own for drawing early.",
    noteContrib:
      "Whoever draws the pension early keeps paying AHV contributions until the reference age.",
    noteDefer:
      "A deferral has to be declared at the latest one year after the reference age. After that you can call the pension for any month; you do not fix a duration in advance.",
    noteLow:
      "For low average incomes the law provides lower reduction rates when drawing early. This is not taken into account here.",
    noteCouple:
      "As soon as both spouses have reached the reference age, the AHV splits the incomes of the years of marriage in half and works out both pensions anew. So take the amounts the forecast states for that time. With an incomplete contribution period the ceiling is lower; this is not taken into account here.",
    noteTransition:
      "The pension supplement for women born from 1961 to 1969 comes on top of the pension and is not subject to the ceiling. It is not included in the figures here.",
    noteRates:
      "The reduction and supplement rates are those in force today. The Federal Council reviews them at least every ten years and can set them anew: for someone who only draws in some years’ time, other rates may apply.",
    aboveMaximum:
      "That is more than the highest retirement pension, {{max}} per month (as of {{year}}). Meant is one person’s pension, without a supplement for deferring.",
    source:
      "Sources: AHVG art. 21, 34, 34ter, 35, 39, 40 and 40a, AHVV art. 55ter and 56bis, AHV/IV leaflets 3.01 and 3.04. Amounts as of {{year}}.",
  },
  taxes: {
    kicker: "Taxes",
    title: "What does taking capital cost?",
    intro:
      "Whoever takes savings from the pension fund, a vested benefits account or pillar 3a as capital pays tax on it once: to the Confederation, the canton, the municipality and the church, apart from all other income. What is paid out in the same year counts together. Here your plan stands next to taking everything in one year.",
    introOnly:
      "Whoever takes savings from the pension fund, a vested benefits account or pillar 3a as capital pays tax on it once: to the Confederation, the canton and the municipality, apart from all other income. What is paid out in the same year counts together. Here your plan stands next to taking everything in one year.",
    where: "Residence and confession",
    whereHint:
      "You live in the canton of {{canton}}. The municipality sets the tax multiplier, the confession the church tax.",
    whereOnly: "Residence",
    whereOnlyHint:
      "You live in the canton of {{canton}}. The municipality sets the tax multiplier. There is no church tax in this canton.",
    municipality: "Municipality of residence",
    confession: "Confession",
    confessionOf: "Confession of {{name}}",
    children: "Children in the household",
    childrenOf: "Children in the household of {{name}}",
    childrenHint:
      "Children in the household set the tariff when you are taxed alone. What counts is the year of the withdrawal, not today.",
    childrenBoth:
      "For children you have together, the lower tariff holds for one of you only.",
    childrenNo: "No",
    childrenYes: "Yes, bears most of their upkeep",
    noteParent:
      "Whoever is taxed alone, lives with children in the same household and bears most of their upkeep pays at the tariff for married couples. For each child this holds for one parent only.",
    noteParentSpousesOnly:
      "Whoever is taxed alone, lives with children in the same household and bears most of their upkeep pays the federal tax at the tariff for married couples. The canton of {{canton}} does not provide for this on capital withdrawals.",
    noteParentOneRate:
      "Whoever is taxed alone, lives with children in the same household and bears most of their upkeep pays the federal tax at the tariff for married couples. The canton of {{canton}} taxes capital withdrawals at the same rate for everyone.",
    noteAge:
      "Ticino converts a capital withdrawal into a pension by age and sex and taxes it at the rate of that pension, at least 2 and at most 3 percent. The age is the year of payout less the year of birth.",
    noteThurgau:
      "In Thurgau the school and church parishes do not coincide with the political municipalities. The calculation uses the total multiplier the canton gives for the municipality: that of the most populous parts. Depending on the part of the municipality, the tax differs from it.",
    choose: "Please choose",
    confessions: {
      reformed: "Protestant Reformed",
      catholic: "Roman Catholic",
      christ_catholic: "Christian Catholic",
      none: "Other or none",
    },
    assets: "Savings and year of withdrawal",
    assetsHint:
      "Enter each pot you want to take as capital on its own, with the year it is paid out. Move the years and see what changes.",
    asset: "Pot {{n}}",
    kind: "Kind",
    kinds: {
      pk: "Pension fund",
      fz: "Vested benefits",
      "3a": "Pillar 3a",
    },
    label: "Name (optional)",
    amount: "Amount, in francs",
    year: "Year of payout",
    invalidYear: "Please enter a year between {{min}} and {{max}}.",
    add: "Add a pot",
    remove: "Remove",
    takeOver: "Take the capital from “Pension or capital”: {{amount}}",
    compare: "The two ways side by side",
    plan: "Your plan",
    together: "Everything in one year",
    sum: "All years together",
    drawn: "Withdrawal",
    federal: "Confederation",
    canton: "Canton",
    municipal: "Municipality",
    church: "Church",
    total: "Taxes",
    open: "still open",
    same: "Your plan takes everything in one year: there is no difference.",
    equal:
      "Your plan costs the same in taxes as taking everything in one year.",
    noDirectory: "The municipalities could not be loaded.",
    less: "Your plan costs {{amount}} less in tax than taking everything in one year.",
    more: "Your plan costs {{amount}} more in tax than taking everything in one year.",
    empty:
      "As soon as a pot has an amount and a year, the taxes are shown here.",
    failed: "The taxes could not be worked out.",
    noCanton:
      "The tariff of the canton of {{canton}} is not in yet. Only the federal tax is worked out so far; canton, municipality and church come on top and are usually the larger part.",
    noMunicipality:
      "Without the municipality of residence, the municipality’s and the church’s taxes are missing from the sums.",
    noCommune:
      "Without the municipality of residence, the municipality’s tax is missing from the sums.",
    noConfession:
      "As long as a confession is missing, the church tax in the sums is not complete.",
    unrecorded:
      "How the church of the chosen confession taxes a capital withdrawal is not on record here yet. The church tax is missing from the sums.",
    needsBirth:
      "Ticino converts a capital withdrawal into a pension by age and sex. Without the date of birth and sex from the conversation, only the federal tax is worked out.",
    notes: "Good to know",
    noteYear:
      "All capital withdrawals of the same year are added up and taxed together. The higher the sum, the higher the rate.",
    noteYearJoint:
      "All capital withdrawals of the same year are added up and taxed together, for married couples and registered partners those of both. The higher the sum, the higher the rate.",
    noteYearApart:
      "All capital withdrawals of the same year are added up and taxed together. The Confederation adds up those of both spouses or registered partners; the canton of {{canton}} taxes each person's withdrawals on their own. The higher the sum, the higher the rate.",
    noteToday:
      "This is worked out with today’s tariffs and multipliers, for future years too. Both change from year to year.",
    noteVaries:
      "In your municipality the multipliers differ by district. This is worked out with the first one the official list names.",
    noteFractions:
      "In your municipality the fractions levy a tax of their own. This is worked out with the rate the official list gives for the municipality; depending on the fraction the tax differs from it.",
    noteEstimate:
      "This is an estimate. The tax office’s assessment is what counts; whether savings can be taken in several parts is up to your pension institution.",
    source: "Sources: DBG Art. 36 and 38, tariff {{year}}.",
    sourceCanton: {
      AG: "Tax Act of the canton of Aargau §§ 43 and 45, tariff {{year}}.",
      AR: "Tax Act of the canton of Appenzell Ausserrhoden Art. 41, tariff {{year}}.",
      BE: "Tax Act of the canton of Bern Art. 44, tariff {{year}}.",
      BL: "Tax Act of the canton of Basel-Landschaft § 36, tariff {{year}}.",
      BS: "Tax Act of the canton of Basel-Stadt §§ 39 and 228, tariff {{year}}.",
      GE: "Act on the taxation of natural persons of the canton of Geneva (LIPP) Art. 41 and 45, tariff {{year}}.",
      FR: "Act on direct cantonal taxes of the canton of Fribourg (LICD) Art. 39, tariff {{year}}.",
      GL: "Tax Act of the canton of Glarus Art. 36, as of {{year}}.",
      GR: "Tax Act of the canton of Graubünden Art. 39 and 40a, tariff {{year}}; inflation-adjusted amounts per the Federal Tax Administration's cantonal sheet.",
      JU: "Tax Act of the canton of Jura (LI) Art. 37, tariff {{year}}.",
      LU: "Tax Act of the canton of Lucerne §§ 58 and 259f, tariff {{year}}.",
      NE: "Act on direct contributions of the canton of Neuchâtel (LCdir) Art. 40bquater and 42, tariff {{year}}.",
      NW: "Tax Act of the canton of Nidwalden Art. 40 and 42, tariff {{year}}.",
      OW: "Tax Act of the canton of Obwalden Art. 38 and 40, as of {{year}}.",
      SG: "Tax Act of the canton of St. Gallen Art. 52, as of {{year}}.",
      SH: "Tax Act of the canton of Schaffhausen Art. 38 and 40, tariff {{year}}.",
      SO: "Tax Act of the canton of Solothurn §§ 44 and 47, tariff {{year}}.",
      TG: "Tax Act of the canton of Thurgau § 39, as of {{year}}.",
      TI: "Tax Act of the canton of Ticino (LT) Art. 35 and 38, tariff {{year}}; conversion into a pension by the table of the Federal Tax Administration (circular 3/2009 of the Ticino tax administration).",
      UR: "Act on direct taxes in the canton of Uri Art. 45, as of {{year}}.",
      VD: "Act on direct cantonal taxes of the canton of Vaud (LI) Art. 47 and 49, tariff {{year}}.",
      ZH: "Tax Act of the canton of Zurich §§ 35 and 37, tariff {{year}}.",
    },
    sourceMultipliers: {
      AG: "Multipliers {{year}}: Cantonal Tax Office of Aargau.",
      AR: "Multipliers {{year}}: Tax Administration of the canton of Appenzell Ausserrhoden.",
      BE: "Multipliers {{year}}: Tax Administration of the canton of Bern.",
      BL: "Multipliers {{year}}: Statistical Office of the canton of Basel-Landschaft.",
      BS: "Multipliers {{year}} of Riehen and Bettingen: Tax Administration of Basel-Stadt. The city of Basel levies no municipal tax.",
      GE: "Communal surcharges {{year}}: canton of Geneva, Service des affaires communales.",
      FR: "Communal coefficients {{year}}: canton of Fribourg, Service des communes; parish coefficients: open data of the canton of Fribourg.",
      GL: "Municipal and church taxes {{year}}: Tax Administration of the canton of Glarus.",
      GR: "Communal multipliers {{year}}: Tax Administration of the canton of Graubünden.",
      JU: "Communal tax quotients and church tax rates {{year}}: canton of Jura, Service des contributions.",
      LU: "Tax units {{year}}: Tax Department of the canton of Lucerne.",
      NE: "Communal coefficients {{year}}: canton of Neuchâtel, Service des contributions.",
      NW: "Multipliers {{year}}, rebates deducted: Tax Office of the canton of Nidwalden.",
      OW: "Multipliers {{year}}: Tax Administration of the canton of Obwalden.",
      SG: "Multipliers {{year}}: Cantonal Tax Office of St. Gallen.",
      SH: "Multipliers {{year}}: Tax Administration of the canton of Schaffhausen.",
      SO: "Multipliers {{year}}: Office for communes of the canton of Solothurn; Dornach per the decision of the Council of State of 30 June 2026.",
      TG: "Multipliers {{year}}: Statistical Office of the canton of Thurgau.",
      TI: "Communal multipliers {{year}}: canton of Ticino, Divisione delle contribuzioni.",
      UR: "Multipliers {{year}}: Tax Office of the canton of Uri.",
      VD: "Communal multipliers {{year}}: Statistique Vaud.",
      ZH: "Multipliers {{year}}: Statistical Office of the canton of Zurich.",
    },
    sourceDirectory:
      "Municipalities: official directory of the Federal Statistical Office, as of {{date}}.",
  },
  deadlines: {
    kicker: "Deadlines",
    title: "What to do by when",
    intro:
      "On the way into retirement some dates cannot be made up for. Here they are for you, worked out from the date of birth and the time you chose for the AHV pension. What only your pension fund’s rules set is listed without a date.",
    dates: "Your dates",
    datesOf: "Dates of {{name}}",
    draw: {
      early: "Worked out with the AHV pension before the reference age.",
      reference: "Worked out with the AHV pension at the reference age.",
      late: "Worked out with the AHV pension after the reference age.",
    },
    change: "Change the time on the AHV page",
    fixed:
      "Drawing earlier or later is not worked out for this year of birth, see the AHV page.",
    span: "{{from}} to {{until}}",
    state: {
      over: "over",
      since: "possible since then",
      reached: "reached",
    },
    open: "Without a date",
    unknown: "This needs the date of birth and the sex from the conversation.",
    failed: "The deadlines could not be loaded.",
    item: {
      ahv_earliest: {
        title: "AHV: drawing early possible from this month at the earliest",
        text: "The retirement pension can be drawn early from the completed 63rd year, from the start of any month.",
        source: "AHVG art. 40",
      },
      ahv_register: {
        title: "Register for the AHV pension",
        text: "Hand in the registration (form 318.370) to the compensation office: about three to four months before you reach the reference age, or, drawing early, before the start you want. It needs time to gather the documents and work out the pension.",
        source: "Leaflet 3.01 no. 8, leaflet 3.04 no. 6",
      },
      ahv_apply: {
        title: "AHV early draw: last day to register",
        text: "The registration has to be handed in by the last day of this month, and you must be able to prove it. Otherwise the pension starts a month later. Drawing early cannot be registered backwards.",
        source: "Leaflet 3.04 no. 6",
      },
      ahv_start: {
        title: "AHV pension starts, as chosen",
        text: "The first month with a pension by the time you chose on the AHV page.",
        source: "AHVG art. 39 and 40",
      },
      ahv_contributions: {
        title: "AHV contributions without work until the end of this month",
        text: "Whoever stops working before the reference age may have to pay contributions as a non-working person, until the end of the month the reference age is reached in. That holds when the pension is drawn early, too.",
        source: "AHVG art. 3, leaflet 3.04 no. 8",
      },
      ahv_reference: {
        title: "AHV pension at the reference age from this month",
        text: "The entitlement to the pension without reduction or supplement begins on the first day of the month after the reference age is reached.",
        source: "AHVG art. 21",
      },
      ahv_defer: {
        title: "Declare the AHV deferral now at the latest",
        text: "Whoever wants to defer the pension has to claim that at the latest one year after reaching the reference age: by ticking the box in form 318.370. After that the pension is set without a supplement.",
        source: "AHVV art. 55quater, leaflet 3.04 no. 18 and 19",
      },
      ahv_call: {
        title: "Call the deferred AHV pension",
        text: "The deferred pension is paid from the month after the call at the earliest (form 318.386). For the start you chose, the call has to reach the compensation office in this month at the latest.",
        source: "Leaflet 3.04 no. 21",
      },
      ahv_latest: {
        title: "AHV deferral ends at the latest",
        text: "The pension cannot be deferred for more than five years. Even then you have to call it in writing.",
        source: "AHVG art. 39, leaflet 3.04 no. 22",
      },
      fund_earliest: {
        title: "Pension fund: earliest retirement a fund’s rules may allow",
        text: "No rules may allow retirement before the completed 58th year. From the completed 63rd year drawing early is in the law; whether your fund allows it sooner is in its rules.",
        source: "BVV 2 art. 1i, BVG art. 13",
      },
      fund_latest: {
        title: "Pension fund: deferral ends at the latest",
        text: "The retirement benefit can only be deferred while you are working, and until the completed 70th year at most.",
        source: "BVG art. 13 and 13b",
      },
      "3a_earliest": {
        title: "Pillar 3a: withdrawal possible from this month at the earliest",
        text: "The assets may be paid out five years before the reference age at the earliest. Before that only in special cases, such as for a home you live in yourself.",
        source: "BVV 3 art. 3",
      },
      "3a_due": {
        title: "Pillar 3a falls due",
        text: "The assets fall due when the reference age is reached, unless you prove that you go on working.",
        source: "BVV 3 art. 3",
      },
      "3a_latest": {
        title: "Pillar 3a: deferral ends at the latest",
        text: "Whoever goes on working can defer the withdrawal by five years beyond the reference age at most.",
        source: "BVV 3 art. 3",
      },
      fz_earliest: {
        title:
          "Vested benefits: withdrawal possible from this month at the earliest",
        text: "The assets of a vested benefits account or policy may be paid out five years before the reference age at the earliest.",
        source: "FZV art. 16",
      },
      fz_due: {
        title: "Vested benefits fall due",
        text: "The assets fall due when the reference age is reached, unless you prove that you go on working.",
        source: "FZV art. 16",
      },
      fz_latest: {
        title: "Vested benefits: deferral ends at the latest",
        text: "Whoever goes on working can defer the withdrawal by five years beyond the reference age at most.",
        source: "FZV art. 16",
      },
      ahv_forecast: {
        title: "Order the pension forecast",
        text: "It is still missing among the documents. The compensation office works it out on request; without it the figure for the AHV page is missing.",
        source: "Leaflet 3.06 no. 1",
      },
      fund_capital: {
        title: "Pension fund: notice period for taking capital",
        text: "The rules may set a period by which taking capital has to be announced. How long it is, only they say: look it up or ask the fund.",
        source: "BVG art. 37 para. 4",
      },
      fund_consent: {
        title: "Pension fund: the partner’s written consent",
        text: "The fund only pays out capital if the spouse or registered partner consents in writing. The fund says in what form it wants the signature.",
        source: "BVG art. 37a",
      },
      fz_consent: {
        title: "Vested benefits: the partner’s written consent",
        text: "The assets are only paid out as capital if the spouse or registered partner consents in writing.",
        source: "FZV art. 16 para. 3",
      },
    },
    notes: "Good to know",
    noteMonth:
      "Each line names a month. Where the day matters, the text says so.",
    noteRules:
      "For the pension fund, these are the limits of the law. What your fund allows and which periods it sets is in its rules.",
    noteTied:
      "The reference age of the pension fund, pillar 3a and vested benefits is the same as the AHV’s.",
    noteMissing:
      "Not listed are the periods for buying into the pension fund, and everything about taxes.",
    source:
      "Sources: AHVG and AHVV as of 1 January 2026; BVG, BVV 2 and BVV 3 as of 1 January 2025; FZV as of 1 January 2024; AHV/IV leaflets 3.01, 3.04 and 3.06 as of 1 January 2026.",
  },
} satisfies Catalog;
