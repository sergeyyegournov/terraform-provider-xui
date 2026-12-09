package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func stringListFrom(list types.List) []string {
	if list.IsNull() || list.IsUnknown() {
		return []string{}
	}
	var elems []types.String
	_ = list.ElementsAs(context.Background(), &elems, false)
	out := make([]string, 0, len(elems))
	for _, elem := range elems {
		out = append(out, elem.ValueString())
	}
	return out
}

func toStringList(items []string) types.List {
	if items == nil {
		items = []string{}
	}
	vals := make([]attr.Value, len(items))
	for i, item := range items {
		vals[i] = types.StringValue(item)
	}
	return types.ListValueMust(types.StringType, vals)
}

func intListFrom(list types.List) ([]int, error) {
	if list.IsNull() || list.IsUnknown() {
		return []int{}, nil
	}
	var elems []types.Int64
	if diags := list.ElementsAs(context.Background(), &elems, false); diags.HasError() {
		return nil, fmt.Errorf("invalid integer list")
	}
	out := make([]int, len(elems))
	for i, elem := range elems {
		out[i] = int(elem.ValueInt64())
	}
	return out, nil
}

func toIntList(items []int) types.List {
	if items == nil {
		items = []int{}
	}
	vals := make([]attr.Value, len(items))
	for i, item := range items {
		vals[i] = types.Int64Value(int64(item))
	}
	return types.ListValueMust(types.Int64Type, vals)
}

func weightMapFrom(m types.Map) (map[int]float64, error) {
	out := map[int]float64{}
	if m.IsNull() || m.IsUnknown() {
		return out, nil
	}
	var raw map[string]types.Float64
	if diags := m.ElementsAs(context.Background(), &raw, false); diags.HasError() {
		return nil, fmt.Errorf("invalid member_weights")
	}
	for key, value := range raw {
		id, err := strconv.Atoi(key)
		if err != nil {
			return nil, fmt.Errorf("member_weights key %q is not an inbound id", key)
		}
		out[id] = value.ValueFloat64()
	}
	return out, nil
}

func toWeightMap(weights map[int]float64) types.Map {
	if len(weights) == 0 {
		return types.MapValueMust(types.Float64Type, map[string]attr.Value{})
	}
	vals := make(map[string]attr.Value, len(weights))
	for id, weight := range weights {
		vals[strconv.Itoa(id)] = types.Float64Value(weight)
	}
	return types.MapValueMust(types.Float64Type, vals)
}

func hostAddressesForState(hosts []string, port int) []string {
	if port <= 0 {
		return nonEmptyStrings(hosts)
	}
	suffix := ":" + strconv.Itoa(port)
	out := make([]string, len(hosts))
	for i, host := range hosts {
		if strings.HasSuffix(host, suffix) {
			addr := strings.TrimSuffix(host, suffix)
			addr = strings.TrimPrefix(addr, "[")
			addr = strings.TrimSuffix(addr, "]")
			out[i] = addr
			continue
		}
		out[i] = host
	}
	return out
}

func nonEmptyStrings(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}
