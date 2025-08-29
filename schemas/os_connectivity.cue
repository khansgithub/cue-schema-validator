package schemas
import "strings"

#os_connectivity: {
	environment: [... #LAB] | [... #PROD]

	project: string
	_project_validate: #project_name_schema & {input: project}
	#project_name_schema: {
		input: string
		s: strings.Split(input, ".")
		_hasFourDelimitedParts: len(s) == 4 & true
		_fitsProjectNameRegex: (s[0] & _project_name)
		_isValidSite: (s[1] & _site)
		_isValidOSEnv: (s[2] & _os_env)
		_isValidOSSite: (s[3] & _os_site)

		_project_name: =~"^[a-z0-9\\-]{1,20}$"
		_site: "site_a" | "site_b"
		_os_env: "stg" | "prd" | "uat" | "dev"
		_os_site: "os_a" | "os_b"
	}

	fabric:       "dcfabric" | "sriovfabric1" | "sriovfabric2"
	network_type: "app" | "pub" | "om" | "kaf" | "syl" | "dns" | "api"
	network_size: >=1 & <=255
	sharing:      "internal" | "external"

	public: bool

	enable_dhcp: bool

	connectivity_status: string | *"none"

	vpn_type?: *"full_mesh" | "full_mesh_rl" | "half_duplex" | "half_duplex_rl"

	vrf_name?: string

	netbox?: [...#netbox_entry] | *[]
	#netbox_entry: =~"^[a-z\\-]+/[0-9]+$" // vlans/1234, route-target/1111

	#non_update_fields: [] // WIP
	#output_properties: []

	#LAB: "LAB1" | "LAB2"

	#PROD: "PROD1" | "PROD21"
}
