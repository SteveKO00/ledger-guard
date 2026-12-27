package main

import rego.v1

deny contains "explicit non-root uid required" if {
    not regex.match(`^[1-9][0-9]*(:[1-9][0-9]*)?$`, object.get(input, "user", ""))
}
deny contains "privileged containers forbidden" if {
    input.privileged
}
deny contains "Docker socket mount forbidden" if {
    some volume in input.volumes
    contains(json.marshal(volume), "docker.sock")
}
