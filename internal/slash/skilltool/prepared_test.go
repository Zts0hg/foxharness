package skilltool

import (
	"reflect"
	"testing"

	"github.com/Zts0hg/foxharness/internal/slash"
	"github.com/Zts0hg/foxharness/internal/toolpolicy"
)

/* TestPreparedAssessmentUsesExactPlannedCommands preserves shell identity and the existing fork enforcement requirement. */
func TestPreparedAssessmentUsesExactPlannedCommands(t *testing.T) {
	plan := slash.ExecutionPlan{Commands: []string{"printf '%s' 'exact value'"}, Fork: true}
	assessment, err := AssessPreparedPlan(toolpolicy.Context{Workspace: t.TempDir()}, "scenario fixture:entry", "fixture:entry", plan, true)
	if err != nil || assessment.Action != "scenario fixture:entry" || assessment.Target != "fixture:entry" || !reflect.DeepEqual(assessment.Commands, plan.Commands) || !assessment.NestedEnforcement || assessment.ReadOnly {
		t.Fatalf("assessment=%#v/%v", assessment, err)
	}
	assessment.Commands[0] = "mutated"
	if plan.Commands[0] != "printf '%s' 'exact value'" {
		t.Fatal("assessment mutated prepared input")
	}
	assessment, err = AssessPreparedPlan(toolpolicy.Context{}, "scenario fixture:entry", "fixture:entry", slash.ExecutionPlan{Fork: true}, false)
	if err != nil || assessment.Behavior != toolpolicy.BehaviorHumanOnly {
		t.Fatalf("missing enforcement=%#v/%v", assessment, err)
	}
}
