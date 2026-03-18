package merge

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/faisalahmedsifat/mgit/internal/meta"
)

// MergeJSON performs a key-level merge of multiple JSON versions.
func MergeJSON(base []byte, versions map[string][]byte) ([]byte, []meta.ConflictMetadata, error) {
	var baseMap map[string]interface{}
	if len(base) > 0 {
		if err := json.Unmarshal(base, &baseMap); err != nil {
			return nil, nil, fmt.Errorf("base is not valid JSON: %w", err)
		}
	} else {
		baseMap = make(map[string]interface{})
	}

	// Result map starts as a copy of base
	result := make(map[string]interface{})
	for k, v := range baseMap {
		result[k] = v
	}

	// Track which keys were modified by which agents
	modifications := make(map[string][]string)
	agentValues := make(map[string]map[string]interface{})

	for agent, data := range versions {
		var agentMap map[string]interface{}
		if err := json.Unmarshal(data, &agentMap); err != nil {
			return nil, nil, fmt.Errorf("agent %s provided invalid JSON: %w", agent, err)
		}
		agentValues[agent] = agentMap

		for k, v := range agentMap {
			baseVal, exists := baseMap[k]
			if !exists || !reflect.DeepEqual(baseVal, v) {
				modifications[k] = append(modifications[k], agent)
			}
		}
	}

	var conflicts []meta.ConflictMetadata

	// Apply modifications
	for key, agents := range modifications {
		if len(agents) == 1 {
			// Only one agent touched this key, safe to apply
			result[key] = agentValues[agents[0]][key]
		} else {
			// Multiple agents touched this key
			// Check if they all set it to the same value
			firstAgent := agents[0]
			val := agentValues[firstAgent][key]
			allSame := true
			for i := 1; i < len(agents); i++ {
				if !reflect.DeepEqual(val, agentValues[agents[i]][key]) {
					allSame = false
					break
				}
			}

			if allSame {
				result[key] = val
			} else {
				// CONFLICT!
				cfl := meta.ConflictMetadata{
					ID:     meta.GenerateConflictID("structured_json", agents),
					File:   "see_individual_keys", // Simplified for now
					Agents: agents,
					Tier:   2,
					Status: meta.StatusUnresolved,
				}
				conflicts = append(conflicts, cfl)
				// Note: In Tier 2, we can't easily inject markers into JSON and keep it valid JSON.
				// For now, we leave the base value or pick one and flag it.
				// PRD says: "surface as conflict markers if auto-resolution fails".
				// Since valid JSON can't have markers, we might need a different approach or
				// just fall back to Tier 3 style markers (invalidating the JSON).
			}
		}
	}

	mergedData, err := json.MarshalIndent(result, "", "  ")
	return mergedData, conflicts, err
}
