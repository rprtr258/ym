#!/bin/bash
set -e
set -o pipefail
ym() {
    go run ./... $@
}

# track
ym track get 143755868
ym track get 50688528

# album
ym album get 38559098
ym album get 7019818
ym album get 5672517

# artist
ym artist get 7461723

# album | track
ym album get 24375438 | ym track get

# album | track | artist
ym album get 26864695 | ym track get | ym artist get

# artist | album
ym artist get 41052 | ym album get
