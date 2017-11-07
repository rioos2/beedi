#!/bin/sh

# exit on any error
set -e
echo "=============== Start RioOS Services =============="
ROOT=$(dirname "${BASH_SOURCE}")
# source $ROOT/"../lib/init.sh"
# source $ROOT/"create-node.sh"

function start_server_usage() {
  echo "Usage:  start.sh[OPTION]"
  echo
  echo "Options:"
  echo " --package | -p  <specify the cluster id> "
  echo " --api-server  <specify the host id> "
  echo " --config  <specify the host id> "
  echo " --help"
  echo "defualt logger level -v=4"
}

#check host parameters are present or not
function parse_params() {
   check_params "$@"
    while
    (( $# > 0 ))
    do
    token="$1"
    shift
    case "$token" in
      (--package|-p)
        PACKAGE="$1"
        if [ -z "$PACKAGE" ]
        then
         start_server_usage
         exit
        fi
        shift
        ;;
      (--api-server)
        API_SERVER="$1"
        if [ -z "$API_SERVER" ]
        then
         API_SERVER="http://127.0.0.1:9636"
         exit
        fi
        shift
        ;;
      (--config)
        CONFIG="$1"
        if [ -z "$CONFIG" ]
        then
          CONFIG=""
         exit
        fi
        shift
        ;;
      (--help|usage)
        start_server_usage
        exit 0
        ;;

      (*)
       start_server_usage
        exit 1
        ;;

    esac
  done
}

#check arguments is passed from commandline
function check_params() {
if [ "$#" -le 0 ]
 then
 echo "NO ARGUMENTS ARE PASSED!!!!!!"
 start_server_usage
exit 0
fi
}


function start_server() {
parse_params "$@"
$ROOT/../cmd/$PACKAGE --api-server=$API_SERVER -v=4
}

start_server "$@"
