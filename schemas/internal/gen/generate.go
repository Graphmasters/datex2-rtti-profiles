package main

// "go generate ./..." in schemas/ writes every generated file of the repository.

// The models of DATEX II v3.7 and v2.
//go:generate go run . -v2 DATEXIISchema_2_2_3_with_definitions.xsd -model ../../v2 -out ../../../datex2v2/model_gen.go -pkg datex2v2
//go:generate go run . -model ../../v3.7-model -out ../../../datex2v3/model_gen.go

// The profile tables.
//go:generate go run . -model ../../v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile DATEXIISchema_2_2_3_with_definitions.xsd -name datex2-v2.3 -var vanilla -pkg profile -out ../../../datex2v2/profile/vanilla_gen.go
//go:generate go run . -model ../../v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile MDM_Datenmodell_Baustellen_04-00-00.xsd -name mdm-baustellen-04-00-00 -var mdm -pkg profile -out ../../../datex2v2/profile/mdm_gen.go
//go:generate go run . -model ../../v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile MDM-Profile_TrafficMessages.xsd -name mdm-verkehrsmeldungen-01-00-00 -var trafficMessages -pkg profile -out ../../../datex2v2/profile/traffic_messages_gen.go
//go:generate go run . -model ../../v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile BaustellenInfoDigitalRoadworksProfile_04-03-00.xsd -name bid-roadworks-04-03-00 -var bid -pkg profile -out ../../../datex2v2/profile/bid_gen.go
//go:generate go run . -model ../../v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -v2profile StrategicRouting.xsd -name strategic-routing-01-00-00 -var strategicRouting -pkg profile -out ../../../datex2v2/profile/strategic_routing_gen.go
//go:generate go run . -model ../../v3.7-model -profile ../../../profile/rtti-situation-v3.7 -out ../../../datex2v3/rtti/profile_gen.go -pkg rtti

// The UML class diagrams in the model pages of the documentation.
//go:generate go run . -model ../../v3.7-model -profile ../../../profile/rtti-situation-v3.7 -views views-v3.7.txt -docs ../../../docs/models-v3.7.md,../../../docs/models-v3.7_de.md
//go:generate go run . -model ../../v2 -v2 DATEXIISchema_2_2_3_with_definitions.xsd -views views-v2.txt -docs ../../../docs/models-v2.md,../../../docs/models-v2_de.md
