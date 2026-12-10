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
} satisfies Catalog;
