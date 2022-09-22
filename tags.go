package cleannacos

// Nacos struct tags recognised by this package. Unlike cleanenv there is no
// environment variable layer: every tag below describes how a field is read
// from Nacos.
const (
	// TagNacosDataID declares the dataId a field is read from. It may be used
	// on a field at any nesting level and applies to the whole subtree.
	TagNacosDataID = "nacos-data-id"
	// TagNacosGroup overrides the group of a field subtree.
	TagNacosGroup = "nacos-group"
	// TagNacosNamespace overrides the namespace of a field subtree.
	TagNacosNamespace = "nacos-namespace"
	// TagNacosDefault is the value used when a field is still at its zero
	// value after the config content was parsed.
	TagNacosDefault = "nacos-default"
	// TagNacosDescription documents a field for GetDescription.
	TagNacosDescription = "nacos-description"
	// TagNacosLayout is the layout used to convert a default value into a
	// time-like field.
	TagNacosLayout = "nacos-layout"
	// TagNacosRequired marks a field that must hold a value once defaults were
	// applied.
	TagNacosRequired = "nacos-required"
	// TagNacosSeparator is the separator used to convert a default value into
	// a slice or map field. It defaults to DefaultSeparator.
	TagNacosSeparator = "nacos-separator"
)
