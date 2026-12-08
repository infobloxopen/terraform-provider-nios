package flex

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-nettypes/cidrtypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/hwtypes"
	"github.com/hashicorp/terraform-plugin-framework-nettypes/iptypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	internaltypes "github.com/infobloxopen/terraform-provider-nios/internal/types"
	"github.com/infobloxopen/terraform-provider-nios/internal/utils"
)

type FrameworkElementFlExFunc[T any, U any] func(context.Context, T, *diag.Diagnostics) U
type FrameworkElementFlExFuncExt[T any, U any, V any] func(context.Context, T, U, *diag.Diagnostics) V

func FlattenString(s string) types.String {
	return types.StringValue(s)
}

// FlattenStringPointerNilAsNotEmpty is a helper function to flatten a string pointer to a string.
// It returns null instead of an empty string.
func FlattenStringPointerNilAsNotEmpty(s *string) types.String {
	if s == nil {
		return types.StringNull()
	}
	return FlattenString(*s)
}

func FlattenStringPointer(s *string) types.String {
	if s == nil {
		return types.StringValue("")
	}
	return FlattenString(*s)
}

// FlattenBoolPointerFalseAsNull is a helper function to flatten a bool pointer to a bool.
// It returns false if the pointer is nil.

// For most fields, API returns false as expected from the provider, so use types.BoolPointerValue() instead.
// In cases where the API returns null instead of False, use FlattenBoolPointerFalseAsNull.
func FlattenBoolPointerFalseAsNull(b *bool) types.Bool {
	if b == nil {
		return types.BoolValue(false)
	}
	return types.BoolValue(*b)
}

func FlattenInt32(i int32) types.Int32 {
	if i == 0 {
		return types.Int32Null()
	}
	return types.Int32Value(i)
}

func FlattenInt32Pointer(i *int32) types.Int32 {
	if i == nil {
		return types.Int32Null()
	}
	return types.Int32Value(*i)
}

func FlattenInt32PointerNull(i *int32) types.Int32 {
	if i == nil {
		return types.Int32Null()
	}
	return FlattenInt32(*i)
}

func FlattenInt64(i int64) types.Int64 {
	if i == 0 {
		return types.Int64Null()
	}
	return types.Int64Value(i)
}

func FlattenInt64Pointer(i *int64) types.Int64 {
	if i == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*i)
}

func FlattenInt64PointerNull(i *int64) types.Int64 {
	if i == nil {
		return types.Int64Null()
	}
	return FlattenInt64(*i)
}

// PreservePlannedNullTtl keeps ttl null after an update when it was planned as null and
// use_ttl is false. NIOS returns the inherited ttl in update responses but not on read,
// so storing it would not match the plan, e.g. on the update forced after an import.
func PreservePlannedNullTtl(planned, flattened types.Int64, useTtl types.Bool) types.Int64 {
	if planned.IsNull() && !useTtl.ValueBool() {
		return types.Int64Null()
	}
	return flattened
}

func FlattenFloat32(f float32) types.Float32 {
	if f == 0 {
		return types.Float32Null()
	}
	return types.Float32Value(f)
}

func FlattenFloat32Pointer(f *float32) types.Float32 {
	if f == nil {
		return types.Float32Null()
	}
	return FlattenFloat32(*f)
}

func FlattenFloat64(f float64) types.Float64 {
	if f == 0 {
		return types.Float64Null()
	}
	return types.Float64Value(f)
}

func FlattenFloat64Pointer(f *float64) types.Float64 {
	if f == nil {
		return types.Float64Null()
	}
	return FlattenFloat64(*f)
}

func FlattenFrameworkMapString(ctx context.Context, m map[string]interface{}, diags *diag.Diagnostics) types.Map {
	if len(m) == 0 {
		return types.MapNull(types.StringType)
	}
	tfMap, d := types.MapValueFrom(ctx, types.StringType, m)
	diags.Append(d...)
	return tfMap
}

func FlattenFrameworkMapOfMapString(ctx context.Context, m map[string]interface{}, diags *diag.Diagnostics) types.Map {
	if len(m) == 0 {
		return types.MapNull(types.MapType{ElemType: types.StringType})
	}
	tfMap, d := types.MapValueFrom(ctx, types.MapType{ElemType: types.StringType}, m)
	diags.Append(d...)
	return tfMap
}

func ExpandFrameworkListString(ctx context.Context, tfList interface {
	basetypes.ListValuable
	ElementsAs(ctx context.Context, target interface{}, allowUnhandled bool) diag.Diagnostics
}, diags *diag.Diagnostics) []string {
	if tfList.IsNull() || tfList.IsUnknown() {
		return make([]string, 0)
	}
	var data []string
	diags.Append(tfList.ElementsAs(ctx, &data, false)...)
	return data
}

func ExpandFrameworkListStringEmptyAsNil(ctx context.Context, tfList interface {
	basetypes.ListValuable
	ElementsAs(ctx context.Context, target interface{}, allowUnhandled bool) diag.Diagnostics
}, diags *diag.Diagnostics) []string {
	if tfList.IsNull() || tfList.IsUnknown() {
		return nil
	}
	var data []string
	diags.Append(tfList.ElementsAs(ctx, &data, false)...)
	return data
}
func FlattenFrameworkUnorderedListNestedBlock[T any, U any](ctx context.Context, data []T, attrTypes map[string]attr.Type, diags *diag.Diagnostics, f FrameworkElementFlExFunc[*T, U]) internaltypes.UnorderedListValue {
	if len(data) == 0 {
		return internaltypes.NewUnorderedListValueNull(types.ObjectType{AttrTypes: attrTypes})
	}

	tfData := ApplyToAll(data, func(t T) U {
		return f(ctx, &t, diags)
	})

	tfList, d := internaltypes.NewUnorderedListValueFrom(ctx, types.ObjectType{AttrTypes: attrTypes}, tfData)

	diags.Append(d...)
	return tfList
}

func ExpandFrameworkListInt32(ctx context.Context, tfList types.List, diags *diag.Diagnostics) []int32 {
	if tfList.IsNull() || tfList.IsUnknown() {
		return nil
	}
	var data []int32
	diags.Append(tfList.ElementsAs(ctx, &data, false)...)
	return data
}

func ExpandFrameworkListInt64(ctx context.Context, tfList types.List, diags *diag.Diagnostics) []int64 {
	if tfList.IsNull() || tfList.IsUnknown() {
		return nil
	}
	var data []int64
	diags.Append(tfList.ElementsAs(ctx, &data, false)...)
	return data
}

func FlattenFrameworkListString(ctx context.Context, l []string, diags *diag.Diagnostics) types.List {
	if len(l) == 0 {
		return types.ListNull(types.StringType)
	}
	tfList, d := types.ListValueFrom(ctx, types.StringType, l)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkListStringNotNull(ctx context.Context, l []string, diags *diag.Diagnostics) types.List {
	if len(l) == 0 {
		emptyList, d := types.ListValueFrom(ctx, types.StringType, []string{})
		diags.Append(d...)
		return emptyList
	}

	tfList, d := types.ListValueFrom(ctx, types.StringType, l)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkUnorderedList[T any](ctx context.Context, elemType attr.Type, data []T, diags *diag.Diagnostics) internaltypes.UnorderedListValue {
	if len(data) == 0 {
		return internaltypes.NewUnorderedListValueNull(elemType)
	}
	tfList, d := internaltypes.NewUnorderedListValueFrom(ctx, elemType, data)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkUnorderedListNotNull[T any](ctx context.Context, elemType attr.Type, data []T, diags *diag.Diagnostics) internaltypes.UnorderedListValue {
	tfList, d := internaltypes.NewUnorderedListValueFrom(ctx, elemType, data)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkListInt32(ctx context.Context, l []int32, diags *diag.Diagnostics) types.List {
	if len(l) == 0 {
		return types.ListNull(types.Int32Type)
	}
	tfList, d := types.ListValueFrom(ctx, types.Int32Type, l)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkListInt32NotNull(ctx context.Context, l []int32, diags *diag.Diagnostics) types.List {
	tfList, d := types.ListValueFrom(ctx, types.Int32Type, l)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkListInt64(ctx context.Context, l []int64, diags *diag.Diagnostics) types.List {
	if len(l) == 0 {
		return types.ListNull(types.Int64Type)
	}
	tfList, d := types.ListValueFrom(ctx, types.Int64Type, l)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkListInt64NotNull(ctx context.Context, l []int64, diags *diag.Diagnostics) types.List {
	tfList, d := types.ListValueFrom(ctx, types.Int64Type, l)
	diags.Append(d...)
	return tfList
}

func FlattenFrameworkListNestedBlock[T any, U any](ctx context.Context, data []T, attrTypes map[string]attr.Type, diags *diag.Diagnostics, f FrameworkElementFlExFunc[*T, U]) types.List {
	if len(data) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: attrTypes})
	}

	tfData := ApplyToAll(data, func(t T) U {
		return f(ctx, &t, diags)
	})

	tfList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: attrTypes}, tfData)

	diags.Append(d...)
	return tfList
}

func FlattenFrameworkListsNestedBlock[T any, U any, V any](ctx context.Context, data []T, model []U, attrTypes map[string]attr.Type, diags *diag.Diagnostics, f FrameworkElementFlExFuncExt[*T, *U, V]) types.List {
	if len(data) == 0 || len(model) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: attrTypes})
	}

	tfData := ApplyToAllMultiSlice(data, model, diags, func(t T, u U) V {
		return f(ctx, &t, &u, diags)
	})

	tfList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: attrTypes}, tfData)

	diags.Append(d...)
	return tfList
}

func FlattenFrameworkNestedBlock[T any, U any](ctx context.Context, data *T, attrTypes map[string]attr.Type, diags *diag.Diagnostics, f FrameworkElementFlExFunc[*T, U]) types.Object {
	if data == nil {
		return types.ObjectNull(attrTypes)
	}
	u := f(ctx, data, diags)
	t, d := types.ObjectValueFrom(ctx, attrTypes, u)
	diags.Append(d...)
	return t
}

func ExpandTime(_ context.Context, dt timetypes.RFC3339, diags *diag.Diagnostics) time.Time {
	t, d := dt.ValueRFC3339Time()
	diags.Append(d...)
	return t
}

func ExpandTimePointer(_ context.Context, dt timetypes.RFC3339, diags *diag.Diagnostics) *time.Time {
	if dt.IsNull() || dt.IsUnknown() {
		return nil
	}
	t, d := dt.ValueRFC3339Time()
	diags.Append(d...)
	return &t
}

func ExpandFrameworkMapString(ctx context.Context, tfMap types.Map, diags *diag.Diagnostics) map[string]interface{} {
	if tfMap.IsNull() || tfMap.IsUnknown() {
		return nil
	}
	elements := make(map[string]string, len(tfMap.Elements()))
	diags.Append(tfMap.ElementsAs(ctx, &elements, false)...)

	elementsNew := make(map[string]interface{}, len(tfMap.Elements()))
	for k, v := range elements {
		elementsNew[k] = v
	}
	return elementsNew
}

// ExpandParsedFrameworkMapString parses interface value and expands a Terraform map of strings into a map of interface{}.
func ExpandParsedFrameworkMapString(ctx context.Context, tfMap types.Map, diags *diag.Diagnostics) map[string]interface{} {
	if tfMap.IsNull() || tfMap.IsUnknown() {
		return nil
	}
	var elements map[string]string
	diags.Append(tfMap.ElementsAs(ctx, &elements, false)...)
	if diags.HasError() {
		return nil

	}

	elementsNew := make(map[string]interface{})

	for key, valStr := range elements {
		parsedValue := utils.ParseInterfaceValueWithIntFallback(valStr)
		elementsNew[key] = parsedValue
	}
	return elementsNew
}

func ExpandFrameworkMapOfMapString(ctx context.Context, tfMap types.Map, diags *diag.Diagnostics) map[string]interface{} {
	if tfMap.IsNull() || tfMap.IsUnknown() {
		return nil
	}
	elements := make(map[string]map[string]string, len(tfMap.Elements()))
	diags.Append(tfMap.ElementsAs(ctx, &elements, false)...)
	elems := make(map[string]string, len(tfMap.Elements()))

	elementsNew := make(map[string]interface{}, len(tfMap.Elements()))
	for k, v := range elements {
		for k1, v1 := range v {
			elems[k1] = v1
		}
		elementsNew[k] = elems
	}
	return elementsNew
}

func ExpandFrameworkListNestedBlock[T any, U any](ctx context.Context, tfList interface {
	basetypes.ListValuable
	ElementsAs(ctx context.Context, target interface{}, allowUnhandled bool) diag.Diagnostics
}, diags *diag.Diagnostics, f FrameworkElementFlExFunc[T, *U]) []U {
	if tfList.IsNull() || tfList.IsUnknown() {
		return make([]U, 0)
	}

	var data []T
	diags.Append(tfList.ElementsAs(ctx, &data, false)...)

	expanded := make([]U, 0, len(data))
	for _, t := range data {
		v := f(ctx, t, diags)
		if v == nil {
			// Skip unknown/null nested objects safely.
			continue
		}
		expanded = append(expanded, *v)
	}

	return expanded
}

func ExpandFrameworkListNestedBlockEmptyAsNil[T any, U any](ctx context.Context, tfList interface {
	basetypes.ListValuable
	ElementsAs(ctx context.Context, target interface{}, allowUnhandled bool) diag.Diagnostics
}, diags *diag.Diagnostics, f FrameworkElementFlExFunc[T, *U]) []U {
	if tfList.IsNull() || tfList.IsUnknown() {
		return nil
	}

	var data []T

	diags.Append(tfList.ElementsAs(ctx, &data, false)...)

	return ApplyToAll(data, func(t T) U {
		return *f(ctx, t, diags)
	})
}
func ExpandFrameworkMapFilterString(ctx context.Context, tfMap types.Map, diags *diag.Diagnostics) string {
	if tfMap.IsNull() || tfMap.IsUnknown() {
		return ""
	}

	elements := make(map[string]string, len(tfMap.Elements()))
	diags.Append(tfMap.ElementsAs(ctx, &elements, false)...)

	var filters []string
	for k, v := range elements {
		// Terraform configuration only supports a single type for map.
		// The API accepts both string and number values for filters.
		// This is a workaround to send number values without quotes and string values with quotes.
		if _, err := strconv.Atoi(v); err == nil {
			filters = append(filters, fmt.Sprintf("%s==%s", k, v))
		} else if _, err := strconv.ParseFloat(v, 64); err == nil {
			filters = append(filters, fmt.Sprintf("%s==%s", k, v))
		} else {
			filters = append(filters, fmt.Sprintf("%s=='%s'", k, v))
		}
	}
	filterStr := strings.Join(filters, " and ")
	return filterStr
}

// ApplyToAll returns a new slice containing the results of applying the function `f` to each element of the original slice `s`.
func ApplyToAll[T, U any](s []T, f func(T) U) []U {
	v := make([]U, len(s))

	for i, e := range s {
		v[i] = f(e)
	}

	return v
}

// ApplyToAllMultiSlice returns a new slice containing the results of applying the function `f` to each element of the original slice `s` and `u`.
func ApplyToAllMultiSlice[T, U, V any](s []T, u []U, d *diag.Diagnostics, f func(T, U) V) []V {
	v := make([]V, len(s))
	if len(s) != len(u) {
		d.Append(diag.NewErrorDiagnostic("the input arrays are not of equal length", fmt.Sprintf("Expected the length of the response returned from API to be same as '%T'", u)))
		return nil
	}
	for i, e := range s {
		v[i] = f(e, u[i])
	}

	return v
}

func ExpandString(v types.String) string {
	return v.ValueString()
}

func ExpandStringPointer(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueStringPointer()
}

func ExpandStringPointerEmptyAsNil(v types.String) *string {
	if v.IsNull() || v.IsUnknown() || v.ValueString() == "" {
		return nil
	}
	return v.ValueStringPointer()
}

func ExpandInt32(v types.Int32) int32 {
	return v.ValueInt32()
}

func ExpandInt32Pointer(v types.Int32) *int32 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueInt32Pointer()
}

func ExpandInt64(v types.Int64) int64 {
	return v.ValueInt64()
}

func ExpandInt64Pointer(v types.Int64) *int64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueInt64Pointer()
}

func ExpandFloat32(v types.Float32) float32 {
	return v.ValueFloat32()
}

func ExpandFloat32Pointer(v types.Float32) *float32 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueFloat32Pointer()
}

func ExpandFloat64(v types.Float64) float64 {
	return v.ValueFloat64()
}

func ExpandFloat64Pointer(v types.Float64) *float64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueFloat64Pointer()
}

func ExpandBool(v types.Bool) bool {
	return v.ValueBool()
}

func ExpandBoolPointer(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueBoolPointer()
}

func ExpandList[U any](ctx context.Context, tfList types.List, u U, diags *diag.Diagnostics) U {
	if tfList.IsNull() || tfList.IsUnknown() {
		return u
	}
	lv, diag := tfList.ToListValue(ctx)
	diags.Append(diag...)
	diags.Append(lv.ElementsAs(ctx, &u, false)...)
	return u
}

func ExpandMACAddress(mac hwtypes.MACAddress) *string {
	if mac.IsNull() || mac.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(mac.StringValue)
}

func FlattenMACAddress(mac *string) hwtypes.MACAddress {
	if mac == nil {
		return hwtypes.NewMACAddressNull()
	}
	return hwtypes.MACAddress{
		StringValue: FlattenStringPointer(mac),
	}
}

func ExpandIPv4Address(ipv4addr iptypes.IPv4Address) *string {
	if ipv4addr.IsNull() || ipv4addr.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(ipv4addr.StringValue)
}

func FlattenIPv4Address(ipv4addr *string) iptypes.IPv4Address {
	if ipv4addr == nil || *ipv4addr == "" {
		return iptypes.NewIPv4AddressNull()
	}
	return iptypes.IPv4Address{
		StringValue: FlattenStringPointer(ipv4addr),
	}
}

func ExpandIPv6Address(ipv6addr iptypes.IPv6Address) *string {
	if ipv6addr.IsNull() || ipv6addr.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(ipv6addr.StringValue)
}

func FlattenIPv6Address(ipv6addr *string) iptypes.IPv6Address {
	if ipv6addr == nil || *ipv6addr == "" {
		return iptypes.NewIPv6AddressNull()
	}
	return iptypes.IPv6Address{
		StringValue: FlattenStringPointer(ipv6addr),
	}
}

func ExpandIPAddress(ipaddr iptypes.IPAddress) *string {
	if ipaddr.IsNull() || ipaddr.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(ipaddr.StringValue)
}

func FlattenIPAddress(ipaddr *string) iptypes.IPAddress {
	if ipaddr == nil || *ipaddr == "" {
		return iptypes.NewIPAddressNull()
	}
	return iptypes.IPAddress{
		StringValue: FlattenStringPointer(ipaddr),
	}
}

func ExpandIPv4CIDR(ipv4addr cidrtypes.IPv4Prefix) *string {
	if ipv4addr.IsNull() || ipv4addr.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(ipv4addr.StringValue)
}

func FlattenIPv4CIDR(ipv4addr *string) cidrtypes.IPv4Prefix {
	if ipv4addr == nil || *ipv4addr == "" {
		return cidrtypes.NewIPv4PrefixNull()
	}
	return cidrtypes.IPv4Prefix{
		StringValue: FlattenStringPointer(ipv4addr),
	}
}

func ExpandIPv6CIDR(ipv6addr cidrtypes.IPv6Prefix) *string {
	if ipv6addr.IsNull() || ipv6addr.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(ipv6addr.StringValue)
}

func FlattenIPv6CIDR(ipv6addr *string) cidrtypes.IPv6Prefix {
	if ipv6addr == nil || *ipv6addr == "" {
		return cidrtypes.NewIPv6PrefixNull()
	}
	return cidrtypes.IPv6Prefix{
		StringValue: FlattenStringPointer(ipv6addr),
	}
}

func ExpandTimeToUnix(time types.String, diags *diag.Diagnostics) *int64 {
	if !time.IsNull() && !time.IsUnknown() {
		startTime, err := utils.ToUnixWithTimezone(time.ValueString())
		if err != nil {
			diags.AddError(
				"Invalid Time or Timezone",
				fmt.Sprintf(
					"Failed to parse time %q: %s",
					time.ValueString(),
					err.Error(),
				),
			)
			return nil
		}
		return &startTime
	}
	return nil
}

func FlattenUnixTime(timestamp *int64, diags *diag.Diagnostics) types.String {
	var (
		time string
		err  error
	)
	if timestamp != nil {
		time, err = utils.FromUnixWithTimezone(*timestamp)
		if err != nil {
			diags.AddError(
				"Invalid Time or Timezone",
				fmt.Sprintf(
					"Failed to format time %d (Unix): %s",
					*timestamp,
					err,
				),
			)
		}
	}
	return types.StringValue(time)
}

func ExpandMACAddr(mac internaltypes.MACAddressValue) *string {
	if mac.IsNull() || mac.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(mac.StringValue)
}

func FlattenMACAddr(mac *string) internaltypes.MACAddressValue {
	if mac == nil {
		return internaltypes.NewMACAddressNull()
	}
	return internaltypes.MACAddressValue{
		StringValue: FlattenStringPointer(mac),
	}
}

func ExpandDUID(duid internaltypes.DUIDValue) *string {
	if duid.IsNull() || duid.IsUnknown() {
		return nil
	}
	return ExpandStringPointer(duid.StringValue)
}

func FlattenDUID(duid *string) internaltypes.DUIDValue {
	if duid == nil {
		return internaltypes.NewDUIDNull()
	}
	return internaltypes.DUIDValue{
		StringValue: FlattenStringPointer(duid),
	}
}

// FilterDHCPOptions is a generic function to filter DHCP options based on planned values
func FilterDHCPOptions[T any](
	ctx context.Context,
	diags *diag.Diagnostics,
	fromOptions []T,
	tfOptions internaltypes.UnorderedListValue,
	attrTypes map[string]attr.Type,
	flattenFunc func(context.Context, *T, *diag.Diagnostics) types.Object,
	expandFunc func(context.Context, types.Object, *diag.Diagnostics) *T,
) internaltypes.UnorderedListValue {
	if len(fromOptions) == 0 || tfOptions.IsNull() || tfOptions.IsUnknown() {
		return internaltypes.NewUnorderedListValueNull(types.ObjectType{AttrTypes: attrTypes})
	}

	// Convert UnorderedListValue to List for processing
	baseList, err := tfOptions.ToListValue(ctx)
	if err != nil {
		diags.AddError(
			"Error converting unordered list",
			fmt.Sprintf("Failed to convert options to list: %s", err),
		)
		return FlattenFrameworkUnorderedListNestedBlock(ctx, fromOptions, attrTypes, diags, flattenFunc)
	}

	// Expand tfOptions (plan) to slice and map
	tfOptionsList := ExpandFrameworkListNestedBlock(ctx, baseList, diags, expandFunc)

	tfOptionsMap := make(map[string]T)
	var tfOrder []string

	for _, opt := range tfOptionsList {
		name := GetOptionName(opt)
		if name != nil {
			tfOptionsMap[*name] = opt
			tfOrder = append(tfOrder, *name)
		}
	}

	// Convert current options (fromOptions) to map
	currentOptionsMap := make(map[string]T)
	for _, opt := range fromOptions {
		name := GetOptionName(opt)
		if name != nil {
			currentOptionsMap[*name] = opt
		}
	}

	// Build result maintaining tfOrder
	var result []T
	for _, name := range tfOrder {
		currentOpt, exists := currentOptionsMap[name]
		if !exists {
			continue
		}

		useOption := GetOptionUseFlag(currentOpt)
		planName := GetOptionName(tfOptionsMap[name])
		if (useOption != nil && *useOption) || (planName != nil) {
			result = append(result, currentOpt)
		}
	}

	// Add any remaining fromOptions not in tfOptions but still valid
	for _, opt := range fromOptions {
		name := GetOptionName(opt)
		if name == nil {
			continue
		}

		_, inPlan := tfOptionsMap[*name]
		useOption := GetOptionUseFlag(opt)
		if !inPlan && useOption != nil && *useOption {
			result = append(result, opt)
		}
	}

	// Return unordered list maintaining order from plan
	return FlattenFrameworkUnorderedListNestedBlock(ctx, result, attrTypes, diags, flattenFunc)
}

// GetOptionName is a generic function that extracts the Name field from DHCP options
func GetOptionName[T any](option T) *string {
	// Use reflection to access the Name field
	val := reflect.ValueOf(option)

	// Handle pointer types by dereferencing
	if val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return nil
		}
		val = val.Elem()
	}

	// Try to get the Name field
	nameField := val.FieldByName("Name")
	if !nameField.IsValid() {
		return nil
	}

	// If Name is a pointer to string
	if nameField.Kind() == reflect.Pointer {
		if nameField.IsNil() {
			return nil
		}
		name := nameField.Elem().String()
		return &name
	}

	// If Name is a string directly
	if nameField.Kind() == reflect.String {
		name := nameField.String()
		return &name
	}

	return nil
}

// GetOptionUseFlag is a generic function that extracts the UseOption field from DHCP options
func GetOptionUseFlag[T any](option T) *bool {
	// Use reflection to access the UseOption field
	val := reflect.ValueOf(option)

	// Handle pointer types by dereferencing
	if val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return nil
		}
		val = val.Elem()
	}

	// Try to get the UseOption field
	useField := val.FieldByName("UseOption")
	if !useField.IsValid() {
		return nil
	}

	// If UseOption is a pointer to bool
	if useField.Kind() == reflect.Pointer {
		if useField.IsNil() {
			return nil
		}
		useBool := useField.Elem().Bool()
		return &useBool
	}

	// If UseOption is a bool directly
	if useField.Kind() == reflect.Bool {
		useBool := useField.Bool()
		return &useBool
	}

	return nil
}
