package mappings

import . "github.com/alu-al1/xml_to_vue/core"

//TODO: alu: assoc Namespace to vue Namespace
//TODO: alu: assoc PropType to vue PropType
//TODO: maybe assoc PropSchema to some known vue PropSchema

const (
	NS_COMPONENT_PROP Namespace = ""
	NS_CLASS          Namespace = "class"
	NS_STYLE          Namespace = "style"
	NS_HANDLER        Namespace = "handler"
	NS_V              Namespace = "vue"
	NS_Q              Namespace = "quasar"
)

const (
	// PT_REF      PropType = "@ref"
	// PT_COMPUTED PropType = "@computed"

	//modificators
	PT_BOUND    PropType = "@v-bind:"
	PT_COMPUTED PropType = "@:"

	PT_SIMPLE  PropType = "@$1=$2"
	PT_HANDLER PropType = "@(e) => {$1}"
	PT_VISIBLE PropType = PT_VIF
	PT_EVENT   PropType = "@@$1=$2"

	//special cases of of PT_SIMPLE
	PT_KEY    PropType = "@key=$2"
	PT_VMODEL PropType = "@v-model="
	PT_VIF    PropType = "@v-if="

	//quasar
	PT_QUASAR PropType = "@q"
	//q: title, icon, name, key and so on
)
