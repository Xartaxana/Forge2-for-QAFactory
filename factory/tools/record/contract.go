// card: C3-1, A27
package record

import (
	"factory/tools/rows"
)

// contract is the one reading of the record language: rows.ReadSchema for
// sections and empty outcomes, rows.Routes for the routes and their stages;
// no free route exists, a record off the stages.yaml routes is refused (NA).
type contract struct {
	*rows.Schema
	stages map[string]rows.Stage
	routes map[string][]string
}

func loadContract(pkg string) (*contract, error) {
	schema, err := rows.ReadSchema(pkg)
	if err != nil {
		return nil, err
	}
	plan, err := rows.Routes(pkg)
	if err != nil {
		return nil, err
	}
	c := &contract{schema, map[string]rows.Stage{}, map[string][]string{}}
	for id, list := range plan {
		for _, stage := range list {
			c.routes[id] = append(c.routes[id], stage.ID)
			c.stages[stage.ID] = stage
		}
	}
	return c, nil
}
