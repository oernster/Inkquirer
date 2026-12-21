module inkquirer

go 1.26.0

require remarkablepro-common v0.0.0

// The shared code is a sibling clone, so a build needs both side by side
// (REQUIREMENTS.md C-5).
replace remarkablepro-common => ../reMarkablePro-common
