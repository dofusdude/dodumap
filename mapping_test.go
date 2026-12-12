package dodumap

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var TestingLangs map[string]LangDictUnity
var TestingData *JSONGameDataUnity

func TestMain(m *testing.M) {
	if os.Getenv("DODUMAP_TEST_UNIT_ONLY") == "1" {
		os.Exit(m.Run())
	}
	path, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	dataPath := filepath.Join(path, "data")
	if configured := os.Getenv("DODUMAP_TEST_DATA_DIR"); configured != "" {
		dataPath = configured
	}
	TestingLangs = ParseRawLanguagesUnity(dataPath)
	if os.Getenv("DODUMAP_TEST_CONDITIONS_ONLY") == "1" {
		TestingData = &JSONGameDataUnity{}
		if err := LoadPersistedElements(filepath.Join(path, "persistent"), "main", 3); err != nil {
			log.Fatal(err)
		}
		os.Exit(m.Run())
	}
	TestingData = ParseRawDataUnity(dataPath)
	err = LoadPersistedElements(filepath.Join(path, "persistent"), "main", 3)
	if err != nil {
		log.Fatal(err)
	}

	if TestingLangs == nil {
		log.Fatal("testingLangs is nil")
	}

	if TestingData == nil {
		log.Fatal("testingData is nil")
	}

	os.Exit(m.Run())
}

// TODO not up-to-date anymore with unity?
// func TestParseSigness1(t *testing.T) {
// 	num, side := ParseSignessUnity("-#1{~1~2 und -}#2")
// 	if !num {
// 		t.Error("num is false")
// 	}
// 	if !side {
// 		t.Error("side is false")
// 	}
// }

// func TestParseSigness2(t *testing.T) {
// 	num, side := ParseSignessUnity("#1{~1~2 und -}#2")
// 	if num {
// 		t.Error("num is true")
// 	}
// 	if !side {
// 		t.Error("side is false")
// 	}
// }

func TestElementValidity(t *testing.T) {
	elementCodes := []string{"cs", "ci", "cv", "ca", "cc", "cw", "pk", "PK", "pl", "cm", "cp", "po", "pf", "pa", "of", "pz"}

	for _, code := range elementCodes {
		num := ElementFromCodeUnity(code)
		if num == nil {
			t.Errorf("Could not find translations for %s", code)
		}
		_, ok := TestingLangs["en"].Texts[num[0]]
		if !ok {
			// ... TODO make it stop :/
			_, ok := TestingLangs["en"].Texts[num[1]]
			if !ok {
				t.Errorf("Could not find translations for %s", code)
			}
		}
	}
}

func TestParseSigness3(t *testing.T) {
	num, side := ParseSignessUnity("#1{~1~2 und }#2")
	if side {
		t.Error("side is true")
	}
	if num {
		t.Error("num is true")
	}
}

func TestParseSigness4(t *testing.T) {
	num, side := ParseSignessUnity("-#1{~1~2 und }-#2")
	if !side {
		t.Error("side is false")
	}
	if !num {
		t.Error("num is false")
	}
}

func conditionTreeDepth(conditionTree *ConditionTreeNodeMapped) int {
	if conditionTree == nil {
		return 0
	}

	// has many children
	if len(conditionTree.Children) > 0 {
		max := 0
		for _, child := range conditionTree.Children {
			depth := conditionTreeDepth(child)
			if depth > max {
				max = depth
			}
		}
		return max + 1
	}

	return 1
}

func printAtomicCondition(condition MappedMultilangCondition) string {
	return fmt.Sprintf("%s %s %d", condition.Templated["de"], condition.Operator, condition.Value)
}

func printTreeToString(node *ConditionTreeNodeMapped, level int) string {
	if node == nil {
		return ""
	}

	var output string
	if !node.IsOperand {
		output += fmt.Sprintf("%s%s\n", strings.Repeat(" ", level*2), *node.Relation)
		for _, child := range node.Children {
			output += printTreeToString(child, level+1)
		}
	} else {
		output += fmt.Sprintf("%s%s\n", strings.Repeat(" ", level*2), printAtomicCondition(*node.Value))
		for _, child := range node.Children {
			output += printTreeToString(child, level+1)
		}
	}
	return output
}

func TestParseConditionSimple(t *testing.T) {
	conditionTree := ParseConditionUnity("cs<25", &TestingLangs, TestingData)

	depth := conditionTreeDepth(conditionTree)
	if depth != 1 {
		t.Errorf("conditionTree depth is not 1: %d\n%s", depth, printTreeToString(conditionTree, 0))
	}

	condition := conditionTree.Value

	if condition.Operator != "<" {
		t.Errorf("operator is not <: %s", condition.Operator)
	}

	if condition.Value != 25 {
		t.Errorf("value is not 25: %d", condition.Value)
	}
	if condition.Templated["de"] != "Zusätzliche Stärke" {
		t.Errorf("templated is not Zusätzliche Stärke: %s", condition.Templated["de"])
	}
}

func TestParseConditionMulti(t *testing.T) {
	toParse := "CS>80&CV>40&CA>40"
	conditionTree := ParseConditionUnity(toParse, &TestingLangs, TestingData)

	if conditionTree == nil {
		t.Errorf("empty tree")
	}

	depth := conditionTreeDepth(conditionTree)
	if depth != 3 {
		t.Errorf("conditionTree depth is not 1: %d\n%s", depth, printTreeToString(conditionTree, 0))
	}

	if conditionTree.Value != nil {
		t.Errorf("expr is nested, must start with operator: %s", conditionTree.Value.Element)
	}

	expected := `and
  and
    Stärke > 80
    Vitalität > 40
  Flinkheit > 40
`

	if printTreeToString(conditionTree, 0) != expected {
		t.Errorf("conditionTree is not as expected. expression: %s, expected tree: \n%s\nbut is:\n%s", toParse, expected, printTreeToString(conditionTree, 0))
	}
}

func TestParseConditionLimboWand(t *testing.T) {
	toParse := "CP<12&CM<6&CW>99"
	conditionTree := ParseConditionUnity(toParse, &TestingLangs, TestingData)

	if conditionTree == nil {
		t.Errorf("empty tree")
	}

	depth := conditionTreeDepth(conditionTree)
	if depth != 3 {
		t.Errorf("conditionTree depth is not 3: %d\n%s", depth, printTreeToString(conditionTree, 0))
	}

	if conditionTree.Value != nil {
		t.Errorf("expr is nested, must start with operator: %s", conditionTree.Value.Element)
	}

	expected := `and
  and
    AP < 12
    BP < 6
  Weisheit > 99
`

	if printTreeToString(conditionTree, 0) != expected {
		t.Errorf("conditionTree is not as expected. expression: %s, expected tree: \n%s\nbut is:\n%s", toParse, expected, printTreeToString(conditionTree, 0))
	}
}

func TestParseOrAndConditionMulti(t *testing.T) {
	toParse := "CS>80&(CV>40|CA>40)"
	conditionTree := ParseConditionUnity(toParse, &TestingLangs, TestingData)

	depth := conditionTreeDepth(conditionTree)
	if depth != 3 {
		t.Errorf("conditionTree depth is not 1: %d\n%s", depth, printTreeToString(conditionTree, 0))
	}

	if conditionTree.Value != nil {
		t.Errorf("expr is nested, must start with operator: %s", conditionTree.Value.Element)
	}

	expected := `and
  Stärke > 80
  or
    Vitalität > 40
    Flinkheit > 40
`

	if printTreeToString(conditionTree, 0) != expected {
		t.Errorf("conditionTree is not as expected. expression: %s, expected tree: \n%s\nbut is:\n%s", toParse, expected, printTreeToString(conditionTree, 0))
	}
}

func TestParseAndConditionUnknowns(t *testing.T) {
	toParse := "KEINE>80&JAU>40"
	conditionTree := ParseConditionUnity(toParse, &TestingLangs, TestingData)

	if conditionTree == nil || len(conditionTree.Children) != 2 || conditionTree.Children[0].Value.ServerExpression != "KEINE>80" || conditionTree.Children[1].Value.ServerExpression != "JAU>40" {
		t.Fatal("unknown requirements must remain in tree")
	}
}

func TestParseConditionEmpty(t *testing.T) {
	toParse := "null"
	conditionTree := ParseConditionUnity(toParse, &TestingLangs, TestingData)

	if conditionTree != nil {
		t.Errorf("conditionTree should be empty with condition \"null\"")
	}
}

func TestDeleteNumHash(t *testing.T) {
	effect_name := DeleteDamageFormatter("Austauschbar ab: #1")
	if effect_name != "Austauschbar ab:" {
		t.Errorf("output is not as expected: %s", effect_name)
	}
}

func TestParseSingularPluralFormatterNormal(t *testing.T) {
	formatted := SingularPluralFormatter("Filzpunkte", 1, "de")
	if formatted != "Filzpunkte" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestParseSingularPluralFormatterPlural(t *testing.T) {
	formatted := SingularPluralFormatter("Kommt in %1 Subgebiet{~pen} vor", 2, "es")
	if formatted != "Kommt in %1 Subgebieten vor" {
		t.Errorf("output is not as expected: %s", formatted)
	}

	formatted = SingularPluralFormatter("Punkt{~pe} erforderlich", 2, "es")
	if formatted != "Punkte erforderlich" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestParseSingularPluralFormatterPluralMulti(t *testing.T) {
	formatted := SingularPluralFormatter("Kommt in %1 Subgebiet{~pen} mit Punkt{~pe} vor", 2, "es")
	if formatted != "Kommt in %1 Subgebieten mit Punkte vor" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestParseSingularPluralFormatterSingularMulti(t *testing.T) {
	formatted := SingularPluralFormatter("Kommt in %1 Subgebiet{~sen} mit Punkt{~se} vor", 1, "es")
	if formatted != "Kommt in %1 Subgebieten mit Punkte vor" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestParseSingularPluralFormatterPluralComplexUnicode(t *testing.T) {
	formatted := SingularPluralFormatter("invocaç{~pões}", 2, "pt")
	if formatted != "invocações" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestParseSingularPluralFormatterPluralDeleteIfSingular(t *testing.T) {
	formatted := SingularPluralFormatter("invocaç{~pões}", 1, "pt")
	if formatted != "invocaç" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestDeleteDamageTemplate(t *testing.T) {
	formatted := DeleteDamageFormatter("#1{~1~2 bis }#2 (Erdschaden)")
	if formatted != "(Erdschaden)" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestDeleteDamageTemplateLevelEnBug(t *testing.T) {
	formatted := DeleteDamageFormatter("+#1{~1~2 to}level #2")
	if formatted != "level" {
		t.Errorf("output is not as expected: %s", formatted)
	}
}

func TestParseNumSpellNameFormatterItSpecial(t *testing.T) {
	input := "Ottieni: #1{{~1~2 - }}#2 kama"
	diceNum := 100
	diceSide := 233
	value := 0
	frNumSigned := 0 // unsigned
	output, _ := NumSpellFormatterUnity(input, "it", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "Ottieni: 100 - 233 kama" {
		t.Errorf("output is not as expected: %s", output)
	}

	if diceNum != 100 {
		t.Errorf("diceNum is not as expected: %d", diceNum)
	}

	if diceSide != 233 {
		t.Errorf("diceSide is not as expected: %d", diceSide)
	}
}

func TestParseNumSpellNameFormatterItSpecialSwitch(t *testing.T) {
	input := "#2: +#1 EP"
	diceNum := 100
	diceSide := 36
	value := 0
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "it", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "36: +100 EP" {
		t.Errorf("output is not as expected: %s", output)
	}

	if diceNum != 100 {
		t.Errorf("diceNum is not as expected: %d", diceNum)
	}

	if diceSide != 36 {
		t.Errorf("diceSide is not as expected: %d", diceSide)
	}
}

func TestParseNumSpellNameFormatterLearnSpellLevel(t *testing.T) {
	input := "Stufe #3 des Zauberspruchs erlernen"
	diceNum := 0
	diceSide := 0
	value := 1746
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "Stufe 1746 des Zauberspruchs erlernen" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterLearnSpellLevel1(t *testing.T) {
	input := "Stufe #3 des Zauberspruchs erlernen"
	diceNum := 0
	diceSide := 1
	value := 0
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "Stufe 1 des Zauberspruchs erlernen" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterDeNormal(t *testing.T) {
	input := "#1{{~1~2 bis }}#2 Kamagewinn"
	diceNum := 100
	diceSide := 233
	value := 0
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "100 bis 233 Kamagewinn" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterMultiValues(t *testing.T) {
	input := "Erfolgschance zwischen #1{{~1~2 und }}#2%"
	diceNum := 1
	diceSide := 2
	value := 0
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "Erfolgschance zwischen 1 und 2%" {
		t.Errorf("output is not as expected: %s", output)
	}

	input = "Erfolgschance zwischen -#1{{~1~2 und -}}#2%"
	diceNum = 1
	diceSide = 2
	value = 0
	frNumSigned = 1
	output, _ = NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "Erfolgschance zwischen -2 und -1%" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterVitaRange(t *testing.T) {
	input := "+#1{{~1~2 bis }}#2 Vitalität"
	diceNum := 0
	diceSide := 300
	value := 0
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, true, &frNumSigned, &frNumSigned)

	if output != "0 bis 300 Vitalität" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterSingle(t *testing.T) {
	input := "Austauschbar ab: #1"
	diceNum := 1
	diceSide := 0
	value := 0
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "Austauschbar ab: 1" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterMinMax(t *testing.T) {
	input := "Verbleib. Anwendungen: #2 / #3" // delete the min max
	diceNum := 2
	diceSide := 5
	value := 6
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)
	if output != "Verbleib. Anwendungen: 5 / 6" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterSpellDiceNum(t *testing.T) {
	input := "Zauberwurf: #1"
	diceNum := 8295
	diceSide := 0
	value := 0
	frNumSigned := 0
	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)

	if output != "Zauberwurf: Geisterklaue" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterEffectsRange(t *testing.T) {
	input := "-#1{{~1~2 bis -}}#2 Luftschaden"
	diceNum := 25
	diceSide := 50
	value := 0
	frNumSigned := 1

	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)
	if diceNum != -50 {
		t.Errorf("diceNum is not as expected: %d", diceNum)
	}

	if diceSide != -25 {
		t.Errorf("diceSide is not as expected: %d", diceSide)
	}

	if output != "-50 bis -25 Luftschaden" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestParseNumSpellNameFormatterMissingWhite(t *testing.T) {
	input := "+#1{{~1~2 to}} level #2"
	diceNum := 1
	diceSide := 0
	value := 0
	frNumSigned := 0

	output, _ := NumSpellFormatterUnity(input, "de", TestingData, &TestingLangs, &diceNum, &diceSide, &value, 0, false, false, false, &frNumSigned, &frNumSigned)
	if output != "1 level" {
		t.Errorf("output is not as expected: %s", output)
	}
}

func TestAlmanaxDays(t *testing.T) {
	calendars := map[int]JSONGameAlamanaxCalendarUnity{
		1: {Id: 1, NpcId: 10, Dates: JSONGameUnityArray[string]{Array: []string{"11/10/*"}}},
		2: {Id: 2, NpcId: 20, Dates: JSONGameUnityArray[string]{Array: []string{"12/10/*"}}},
		3: {Id: 3, NpcId: 30, Dates: JSONGameUnityArray[string]{Array: []string{"13/10/*"}}},
		4: {Id: 4, NpcId: 40, Dates: JSONGameUnityArray[string]{Array: []string{"14/10/2025", "12/10/2026"}}}, // moving holiday
		5: {Id: 5, NpcId: 50, Dates: JSONGameUnityArray[string]{Array: []string{"*/10/*", "13/10/*"}}},        // seasonal bonus
	}

	from := time.Date(2026, 10, 11, 0, 0, 0, 0, time.UTC)
	days := AlmanaxDays(calendars, from, from.AddDate(0, 0, 2))

	expected := map[int][]string{
		10: {"2026-10-11"},
		40: {"2026-10-12"},
		30: {"2026-10-13"},
	}
	if !reflect.DeepEqual(days, expected) {
		t.Errorf("expected %v, got %v", expected, days)
	}
}
