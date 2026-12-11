package main

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// line is one municipality's multipliers in hundredths of a percent of the canton's simple tax: its own, and each
// church's by confession. Varies marks one whose parts levy differently: the figures are those of the first part
// the list names, in Vaud the one figure it gives for the commune (see vaudFractions).
type line struct {
	Number                             int
	Municipality                       int64
	Reformed, Catholic, ChristCatholic int64
	Varies                             bool
}

// converter reads one canton's list as downloaded, for one tax year. places is the canton's municipalities by name
// (see place): the lists without BFS numbers are matched against it, and every list has to name each of them.
type converter func(download []byte, year int, places map[string]int) ([]line, error)

// The lists, each from the canton's own office:
//   - AG: Kantonales Steueramt, "Verzeichnis der Gemeinde- und Kirchensteuerfüsse für das Jahr …", a PDF; what is
//     read is its text, as "pdftotext -layout" writes it. Linked from
//     https://www.ag.ch/de/themen/steuern-finanzen/steuern/steuern-berechnen/steuerberechnungen-neu
//   - AR: Kantonale Steuerverwaltung, "Steuerfüsse … natürliche Personen", a PDF; what is read is its text, as
//     "pdftotext -layout" writes it:
//     https://ar.ch/fileadmin/user_upload/Departement_Finanzen/Steuerverwaltung/Bibliothek/2026/Steuerfuesse_2026.pdf
//   - BE: Steuerverwaltung, "Steueranlagen der Gemeinden von 1983 bis …":
//     https://www.sv.fin.be.ch/content/dam/sv_fin/dokumente/de/gemeindeanlagen_de_fr.xlsx
//   - BL: Statistisches Amt, "Steuerfüsse und Steuersätze der Einwohner- und Kirchgemeinden" (T_26_18), the Excel
//     export, which is HTML in windows-1252: https://statistik.bl.ch/web_portal/export/20069
//   - BS: Steuerverwaltung, "Verzeichnis der Ansätze, Devisenkurse, Abzüge und Freibeträge für die Steuern von
//     natürlichen Personen" (18000), a PDF; what is read is its text, as "pdftotext -layout" writes it:
//     https://media.bs.ch/original_file/533ad44a44ceaf9be3374016c8f8bfecd7ab184a/18000-mb-np-ansaetze-devisenkurse-abzuege-freibetraege-v2026.pdf
//   - GE: the canton's office for the communes, "Taux de centimes additionnels":
//     https://www.ge.ch/document/fiscalite-communes-taux-centimes-additionnels
//   - FR: Service des communes, "Coefficients et taux d'impôts" (label "communes"), the XLSX:
//     https://www.fr.ch/cafcom/print/xls?rapport=coefficients_et_taux_impots&year=2026&entityType=COMMUNE
//     and the Catholic and Reformed parish coefficients (labels "catholic" and "reformed") of the canton's open data:
//     https://opendata.fr.ch/api/explore/v2.1/catalog/datasets/18_03_coefficients_impots_catholiques/exports/csv?use_labels=true
//     https://opendata.fr.ch/api/explore/v2.1/catalog/datasets/18_03_coefficients_impots_reformes/exports/csv?use_labels=true
//   - GL: Kantonale Steuerverwaltung, "Gemeinde- und Kirchensteuer …", a PDF; what is read is its text, as
//     "pdftotext -layout" writes it: https://www.gl.ch/public/upload/assets/63795/004%20Gemeindezuschl%C3%A4ge%202026.pdf
//   - GR: Steuerverwaltung, "Gemeindesteuerfüsse …", a PDF; what is read is its text, as "pdftotext -layout" writes
//     it: https://www.gr.ch/DE/institutionen/verwaltung/dfg/stv/berechnen/Documents/gemeindesteuerfuesse2026.pdf
//   - JU: Service des contributions, "Quotités d'impôt des communes et taux impôts …", a PDF; what is read is its
//     text, as "pdftotext -layout" writes it:
//     https://www.jura.ch/Htdocs/Files/v/df8873b29ac94b19ca37ba3cd2342e441d1d36d69901ca072f0552c0edab3822.pdf/quotites_2026.pdf
//   - LU: Dienststelle Steuern, "Steuereinheiten …" for natural persons, a PDF read like Aargau's. Linked from
//     https://steuern.lu.ch/publikationen/nav_einheiten_tarife
//   - NE: Service des contributions, "Coefficients et barèmes", the page itself:
//     https://www.ne.ch/themes/impots/coefficients-et-baremes
//   - NW: Kantonales Steueramt, "Steuerfüsse … (natürliche Personen)", a PDF; what is read is its text, as
//     "pdftotext -layout" writes it:
//     https://www.steuern-nw.ch/app/uploads/2025/12/NW-1173433-v1-Steuerfuesse_2026.pdf
//   - OW: Steuerverwaltung, "Steuerfüsse …", the page itself:
//     https://www.ow.ch/publikationen/8258
//   - SG: Kantonales Steueramt, "Steuerfüsse der Gemeinden des Kantons St. Gallen im Jahr …", a PDF read like
//     Aargau's. Linked from
//     https://www.sg.ch/steuern-finanzen/steuern/formulare-wegleitungen/einkommens-vermoegenssteuer-privatpersonen.html
//   - SH: Kantonale Steuerverwaltung, "Steuerfüsse …", a PDF; what is read is its text, as "pdftotext -layout"
//     writes it: https://sh.ch/CMS/get/file/7a9bb85b-3d02-4076-bec3-9f9936e71009
//   - SO: Amt für Gemeinden, "Statistische Mitteilung Steuern und Gebühren …", a PDF; what is read is its text, as
//     "pdftotext -layout" writes it:
//     https://so.ch/fileadmin/internet/vwd/vwd-agem/pdf/Gemeindefinanzen/Statistik/2026/Statistische_Mitteilung_Steuern_und_Gebuehren_2026_V3.0.pdf
//     Dornach's 2026 figure is the Regierungsratsbeschluss 2026/1230 of 30 June 2026 (rrb.so.ch), because the list
//     prints the previous year's.
//   - TG: Amt für Daten und Statistik, "Gesamtsteuerfüsse der Thurgauer Gemeinden", the CSV export:
//     https://data.tg.ch/api/explore/v2.1/catalog/datasets/sk-stat-70/exports/csv
//   - TI: Divisione delle contribuzioni, "Moltiplicatori d'imposta comunale", the page itself:
//     https://www4.ti.ch/dfe/dc/sportello/moltiplicatori-comunali
//   - UR: Amt für Steuern, "Steuersätze … für die Kantons- und Gemeindesteuern der natürlichen Personen", a PDF; what
//     is read is its text, as "pdftotext -layout" writes it: https://www.ur.ch/_doc/439283
//   - VD: Statistique Vaud, "Taux d'imposition de 1990 à …, par commune" (T22.18_Taux-impot_depuis-1990.xlsx), from
//     https://www.vd.ch/etat-droit-finances/statistique/statistiques-par-domaine/18-finances-publiques-et-administration/finances-communales
//   - ZH: Statistisches Amt, the municipal multipliers since 2012:
//     https://www.web.statistik.zh.ch/ogd/data/steuerfuesse/kanton_zuerich_stf_timeseries.csv
var cantons = map[string]converter{
	"AG": Aargau,
	"AR": AppenzellOuter,
	"BE": Bern,
	"BL": BaselLand,
	"BS": BaselCity,
	"GE": Geneva,
	"GL": Glarus,
	"GR": Grisons,
	"JU": Jura,
	"LU": Lucerne,
	"NE": Neuchatel,
	"NW": Nidwalden,
	"OW": Obwalden,
	"SG": StGallen,
	"SH": Schaffhausen,
	"SO": Solothurn,
	"TG": Thurgau,
	"TI": Ticino,
	"UR": Ur,
	"VD": Vaud,
	"ZH": Zurich,
}

func known() []string {
	names := slices.Collect(maps.Keys(cantons))
	names = append(names, slices.Collect(maps.Keys(gathered))...)
	slices.Sort(names)
	return names
}

// gathered are the cantons whose list comes in several downloads, by label: run reads each label's file and passes
// them to the converter together.
var gathered = map[string]func(downloads map[string][]byte, year int, places map[string]int) ([]line, error){
	"FR": Fribourg,
}

// written is the lines as package tax embeds them, by number:
// "number,municipality,reformed,catholic,christ_catholic,varies".
func written(lines []line) []byte {
	slices.SortFunc(lines, func(a, b line) int { return cmp.Compare(a.Number, b.Number) })
	var buf bytes.Buffer
	out := csv.NewWriter(&buf)
	for _, l := range lines {
		varies := "0"
		if l.Varies {
			varies = "1"
		}
		_ = out.Write([]string{
			strconv.Itoa(l.Number), strconv.FormatInt(l.Municipality, 10), strconv.FormatInt(l.Reformed, 10),
			strconv.FormatInt(l.Catholic, 10), strconv.FormatInt(l.ChristCatholic, 10), varies,
		})
	}
	out.Flush()
	return buf.Bytes()
}

// folded maps what the lists write differently from the directory: capitals without accents, ligatures.
var folded = strings.NewReplacer(
	"À", "A", "Â", "A", "Ä", "A", "Ç", "C", "É", "E", "È", "E", "Ê", "E", "Ë", "E", "Î", "I", "Ï", "I",
	"Ô", "O", "Ö", "O", "Œ", "OE", "Ù", "U", "Û", "U", "Ü", "U",
)

// place is the name a municipality is matched by: capitals without accents, without the canton the directory adds
// to tell namesakes apart ("Buchs (SG)") and without a leading article ("Le Grand-Saconnex").
func place(name, canton string) string {
	name = strings.TrimSuffix(strings.TrimSpace(name), " ("+canton+")")
	name = folded.Replace(strings.ToUpper(name))
	name = strings.TrimPrefix(name, "LE ")
	return strings.Join(strings.Fields(name), " ")
}

// placesOf reads the canton's municipalities out of the embedded directory ("number,canton,name"), by place.
func placesOf(directory []byte, canton string) (map[string]int, error) {
	rows, err := csv.NewReader(bytes.NewReader(directory)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("directory of municipalities: %w", err)
	}
	places := map[string]int{}
	for _, row := range rows {
		if len(row) != 3 || row[1] != canton {
			continue
		}
		number, err := strconv.Atoi(row[0])
		if err != nil {
			return nil, fmt.Errorf("directory of municipalities: %w", err)
		}
		key := place(row[2], canton)
		if _, twice := places[key]; twice {
			return nil, fmt.Errorf("directory of municipalities: two called %q in %s", key, canton)
		}
		places[key] = number
	}
	if len(places) == 0 {
		return nil, fmt.Errorf("directory of municipalities: none in %s", canton)
	}
	return places, nil
}

// of checks that a list which holds one year alone is the one asked for: heading finds the year in its title.
func of(download []byte, heading *regexp.Regexp, year int) error {
	m := heading.FindSubmatch(download)
	if m == nil {
		return errors.New("no heading that names the year")
	}
	if string(m[1]) != strconv.Itoa(year) {
		return fmt.Errorf("the list is of %s, not of %d", m[1], year)
	}
	return nil
}

// complete checks that the list named every municipality of the canton, once.
func complete(lines []line, places map[string]int) error {
	seen := map[int]bool{}
	for _, l := range lines {
		if seen[l.Number] {
			return fmt.Errorf("municipality %d twice", l.Number)
		}
		seen[l.Number] = true
	}
	var missing []string
	for name, number := range places {
		if !seen[number] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return fmt.Errorf("no multipliers for %s", strings.Join(missing, ", "))
	}
	return nil
}

// hundredths reads a multiplier given in percent ("45.49") as hundredths of a percent; factor 100 reads one given
// as a multiple of the simple tax ("1.54").
func hundredths(v string, factor float64) (int64, error) {
	f, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
	if err != nil || f < 0 {
		return 0, fmt.Errorf("%q is no multiplier", v)
	}
	return int64(math.Round(f * 100 * factor)), nil
}

// Zurich reads the time series of Zurich's multipliers, in percent. It gives each church's multiplier together
// with the municipality's; here it stands alone. Up to three values per column are a municipality whose parts
// (school or parish) levy differently.
func Zurich(download []byte, year int, places map[string]int) ([]line, error) {
	rows, err := table(bytes.NewReader(download))
	if err != nil {
		return nil, err
	}
	var lines []line
	for _, row := range rows {
		if row["YEAR"] != strconv.Itoa(year) {
			continue
		}
		num := func(column string) (int64, error) {
			v, err := strconv.ParseInt(row[column], 10, 64)
			if err != nil || v <= 0 {
				return 0, fmt.Errorf("%s %s: %q is no multiplier", row["GDE_NAME"], column, row[column])
			}
			return v * 100, nil
		}
		number, err := strconv.Atoi(row["BFSNR"])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", row["GDE_NAME"], err)
		}
		l := line{Number: number}
		if l.Municipality, err = num("STF_O_KIRCHE1"); err != nil {
			return nil, err
		}
		for column, into := range map[string]*int64{"STF_REF1": &l.Reformed, "STF_KATH1": &l.Catholic, "STF_CKRKATH1": &l.ChristCatholic} {
			with, err := num(column)
			if err != nil {
				return nil, err
			}
			if with < l.Municipality {
				return nil, fmt.Errorf("%s %s: below the municipality's own", row["GDE_NAME"], column)
			}
			*into = with - l.Municipality
		}
		for _, column := range []string{"STF_O_KIRCHE2", "STF_REF2", "STF_KATH2", "STF_CKRKATH2"} {
			if v := row[column]; v != "" && v != "0" {
				l.Varies = true
			}
		}
		lines = append(lines, l)
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("no row for %d", year)
	}
	return lines, complete(lines, places)
}

// Bern reads the sheet "Daten Gde": one row per year and municipality, or per part of one where parishes cut
// across it, with the multipliers as multiples of the simple tax (1.54, 0.184).
func Bern(download []byte, year int, places map[string]int) ([]line, error) {
	rows, err := sheet(download, "Daten Gde")
	if err != nil {
		return nil, err
	}
	_, head, ok := column(rows, func(h string) bool { return h == "STJ" })
	if !ok {
		return nil, errors.New("no header row")
	}
	col := map[string]string{}
	for letter, name := range rows[head] {
		col[name] = letter
	}
	names := []string{"Anlage Gde NP", "reformiert", "römisch-katholisch", "christ-katholisch"}
	for _, name := range append([]string{"STJ", "BFS-Nr."}, names...) {
		if col[name] == "" {
			return nil, fmt.Errorf("no column %q", name)
		}
	}
	byNumber := map[int]*line{}
	var lines []*line
	for _, row := range rows[head+1:] {
		if row[col["STJ"]] != strconv.Itoa(year) {
			continue
		}
		number, err := strconv.Atoi(row[col["BFS-Nr."]])
		if err != nil {
			return nil, fmt.Errorf("municipality %q: %w", row[col["BFS-Nr."]], err)
		}
		l := line{Number: number}
		for i, into := range []*int64{&l.Municipality, &l.Reformed, &l.Catholic, &l.ChristCatholic} {
			if *into, err = hundredths(row[col[names[i]]], 100); err != nil {
				return nil, fmt.Errorf("municipality %d, %s: %w", number, names[i], err)
			}
		}
		if first := byNumber[number]; first != nil {
			if l != *first {
				first.Varies = true
			}
			continue
		}
		byNumber[number] = &l
		lines = append(lines, &l)
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("no row for %d", year)
	}
	out := make([]line, len(lines))
	for i, l := range lines {
		out[i] = *l
	}
	return out, complete(out, places)
}

// Vaud reads the sheet "Annuaire-site": one row per commune with its OFS number and a column per year, in percent
// of the canton's base tax. There is no church tax.
func Vaud(download []byte, year int, places map[string]int) ([]line, error) {
	rows, err := sheet(download, "Annuaire-site")
	if err != nil {
		return nil, err
	}
	number, head, ok := column(rows, func(h string) bool { return h == "No OFS" })
	if !ok {
		return nil, errors.New("no header row")
	}
	// The year's header may carry a footnote: "2026 (6)".
	value := ""
	for letter, h := range rows[head] {
		if h == strconv.Itoa(year) || strings.HasPrefix(h, strconv.Itoa(year)+" ") {
			value = letter
		}
	}
	if value == "" {
		return nil, fmt.Errorf("no column for %d", year)
	}
	var lines []line
	for _, row := range rows[head+1:] {
		// Districts and the canton's averages have no number.
		n, err := strconv.Atoi(row[number])
		if err != nil {
			continue
		}
		l := line{Number: n, Varies: vaudFractions[n]}
		if l.Municipality, err = hundredths(row[value], 1); err != nil {
			return nil, fmt.Errorf("commune %d: %w", n, err)
		}
		lines = append(lines, l)
	}
	if len(lines) == 0 {
		return nil, errors.New("no commune in it")
	}
	return lines, complete(lines, places)
}

// vaudFractions is the communes of the Vallée de Joux, L'Abbaye and Le Chenit: their fractions (Les Bioux, Le
// Brassus, Le Sentier, L'Orient) levy a tax of their own, each listed apart in the decrees, where the list gives one figure
// for the commune. Direction des finances communales, "Arrêtés d'imposition".
var vaudFractions = map[int]bool{5871: true, 5872: true}

// Geneva reads the sheet "Taux centimes add": one row per commune by name, in capitals, and a column per year, in
// centimes per franc of base tax. There is no church tax.
func Geneva(download []byte, year int, places map[string]int) ([]line, error) {
	rows, err := sheet(download, "Taux centimes add")
	if err != nil {
		return nil, err
	}
	value, head, ok := column(rows, func(h string) bool { return h == strconv.Itoa(year) })
	if !ok {
		return nil, fmt.Errorf("no column for %d", year)
	}
	var lines []line
	for _, row := range rows[head+1:] {
		name := row["A"]
		// The averages at the foot.
		if name == "" || strings.HasPrefix(strings.ToUpper(name), "TOTAL") {
			continue
		}
		n, ok := places[place(name, "GE")]
		if !ok {
			return nil, fmt.Errorf("%q is no commune of the directory", name)
		}
		l := line{Number: n}
		if l.Municipality, err = hundredths(row[value], 1); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		lines = append(lines, l)
	}
	return lines, complete(lines, places)
}

// aargauLine is a municipality of Aargau's list: its name, its multiplier, the three churches', and those of
// further parishes parts of it belong to.
var aargauLine = regexp.MustCompile(`^(\S.*?) {2,}(\d+) +(\d+) +(\d+) +(\d+)((?: +\d+)*) *$`)

// aargauYear is the list's title: "… für das Jahr 2026 (Steuerfuss Kanton 103 %)".
var aargauYear = regexp.MustCompile(`für\s+das\s+Jahr\s+(\d{4})`)

// Aargau reads the text of the list, in percent. A municipality with further parishes ("Kirche 1" to "Kirche 5")
// varies.
func Aargau(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, aargauYear, year); err != nil {
		return nil, err
	}
	var lines []line
	for text := range strings.SplitSeq(string(download), "\n") {
		m := aargauLine.FindStringSubmatch(strings.TrimRight(text, "\r"))
		if m == nil {
			continue
		}
		n, ok := places[place(m[1], "AG")]
		if !ok {
			return nil, fmt.Errorf("%q is no municipality of the directory", m[1])
		}
		l := line{Number: n, Varies: strings.TrimSpace(m[6]) != ""}
		for i, into := range []*int64{&l.Municipality, &l.Reformed, &l.Catholic, &l.ChristCatholic} {
			v, err := hundredths(m[2+i], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", m[1], err)
			}
			*into = v
		}
		lines = append(lines, l)
	}
	return lines, complete(lines, places)
}

var (
	// stGallenLine is a municipality of St. Gallen's list, or a part of one (indented): its name, the rate of the
	// property tax, its multiplier, the Catholic and the Evangelical parish's, and the sums with the canton's. "--"
	// stands where a figure is given for the parts instead.
	stGallenLine = regexp.MustCompile(`^( *)(\S.*?) {2,}(?:[\d.]+|--) +(\d+) +(\d+|--) +(\d+|--) +(?:\d+|--) +(?:\d+|--) *$`)
	// The Christ Catholic parish levies the same in the whole canton, said in the list's remarks.
	stGallenChristCatholic = regexp.MustCompile(`christkatholischen\s+Kirchgemeinde\s+beträgt\s+im\s+ganzen\s+Kanton\s+(\d+)\s+Prozent`)
	// The list's title: "Steuerfüsse der Gemeinden des Kantons St. Gallen im Jahr 2026".
	stGallenYear = regexp.MustCompile(`Kantons\s+St\.\s*Gallen\s+im\s+Jahr\s+(\d{4})`)
)

// StGallen reads the text of the list, in percent. Parishes cut across municipalities: a municipality whose parts
// are listed with other figures than its own varies, and one given by its parts alone takes the first part's.
func StGallen(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, stGallenYear, year); err != nil {
		return nil, err
	}
	everywhere := stGallenChristCatholic.FindSubmatch(download)
	if everywhere == nil {
		return nil, errors.New("no Christ Catholic multiplier in the remarks")
	}
	christCatholic, err := hundredths(string(everywhere[1]), 1)
	if err != nil {
		return nil, err
	}
	var lines []line
	// Whether the municipality the parts belong to still lacks its churches' figures.
	open := false
	for text := range strings.SplitSeq(string(download), "\n") {
		m := stGallenLine.FindStringSubmatch(strings.TrimRight(text, "\r"))
		if m == nil {
			continue
		}
		churches := func() (catholic, reformed int64, err error) {
			if catholic, err = hundredths(m[4], 1); err != nil {
				return 0, 0, fmt.Errorf("%s: %w", m[2], err)
			}
			if reformed, err = hundredths(m[5], 1); err != nil {
				return 0, 0, fmt.Errorf("%s: %w", m[2], err)
			}
			return catholic, reformed, nil
		}
		if m[1] != "" {
			if len(lines) == 0 {
				return nil, fmt.Errorf("%q: a part before any municipality", m[2])
			}
			catholic, reformed, err := churches()
			if err != nil {
				return nil, err
			}
			of := &lines[len(lines)-1]
			switch {
			case open:
				of.Catholic, of.Reformed, open = catholic, reformed, false
			case catholic != of.Catholic || reformed != of.Reformed:
				of.Varies = true
			}
			continue
		}
		if open {
			return nil, fmt.Errorf("no parish figures before %q", m[2])
		}
		n, ok := places[place(m[2], "SG")]
		if !ok {
			return nil, fmt.Errorf("%q is no municipality of the directory", m[2])
		}
		l := line{Number: n, ChristCatholic: christCatholic}
		if l.Municipality, err = hundredths(m[3], 1); err != nil {
			return nil, fmt.Errorf("%s: %w", m[2], err)
		}
		if m[4] == "--" || m[5] == "--" {
			open = true
		} else if l.Catholic, l.Reformed, err = churches(); err != nil {
			return nil, err
		}
		lines = append(lines, l)
	}
	if open {
		return nil, errors.New("no parish figures for the last municipality")
	}
	return lines, complete(lines, places)
}
