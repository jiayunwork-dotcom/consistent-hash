package migration

import "sort"

type Step struct {
	Key    string
	Source string
	Dest   string
}

type MigrationPlan struct {
	Steps []Step
}

func ComputeMigration(before, after func(string) string, keys []string) *MigrationPlan {
	plan := &MigrationPlan{}
	if before == nil || after == nil {
		return plan
	}

	for _, key := range keys {
		src := before(key)
		dst := after(key)
		if src != dst && src != "" && dst != "" {
			plan.Steps = append(plan.Steps, Step{
				Key:    key,
				Source: src,
				Dest:   dst,
			})
		}
	}

	sort.Slice(plan.Steps, func(i, j int) bool {
		return plan.Steps[i].Key < plan.Steps[j].Key
	})
	return plan
}

func (p *MigrationPlan) AffectedKeys() int {
	return len(p.Steps)
}

func (p *MigrationPlan) BySource() map[string][]Step {
	result := make(map[string][]Step)
	for _, step := range p.Steps {
		result[step.Source] = append(result[step.Source], step)
	}
	return result
}

func (p *MigrationPlan) ByDest() map[string][]Step {
	result := make(map[string][]Step)
	for _, step := range p.Steps {
		result[step.Dest] = append(result[step.Dest], step)
	}
	return result
}

func (p *MigrationPlan) Percentage(totalKeys int) float64 {
	if totalKeys <= 0 {
		return 0
	}
	return float64(len(p.Steps)) / float64(totalKeys) * 100
}

func (p *MigrationPlan) Reverse() *MigrationPlan {
	reversed := &MigrationPlan{
		Steps: make([]Step, len(p.Steps)),
	}
	for i, step := range p.Steps {
		reversed.Steps[i] = Step{
			Key:    step.Key,
			Source: step.Dest,
			Dest:   step.Source,
		}
	}
	return reversed
}
