RIO/OS Core : Code name: `beedi`
====

This repository comprises of the following daemons.

- `controller-manager`
- `scheduler`
- `executor`
- `gulp`
- `nodelet`
- `storlet`
- `prometheus`

### Requirements


[Golang 1.9 > +](http://www.golang.org/dl)


## Running

You need the api server (`7443`) and watch server (`8443`) are running.

The certificates are needed [`service-account.key, server-ca.cert.pem, api-server.crt, controller.rioconfig, scheduler.rioconfig, nodelet.rioconfig, storlet.rioconfig, client-prometheus.cert.pem, client-prometheus.key, gulp.rioconfig`] in directory `/var/lib/rioos/config/`

Read the design documentation for information about the certificate keys.

###

**controller-manager**

A controller manager that interfaces with the api-server

```
./_outputs/rioos-nodelet --api-server=https://localhost:7443 --watch-server=https://localhost:8443 --service-account-private-key-file=/var/lib/rioos/config/service-account.key --root-ca-file=/var/lib/rioos/config/server-ca.cert.pem --use-service-account-credentials --rioconfig=/var/lib/rioos/config/controller.rioconfig --concurrent-serviceaccount-token-syncs=2 -v=4

```

**scheduler**

A scheduler that schedule the request in the node.

```
_outputs/rioos-scheduler -v=4 --api-server=https://localhost:7443  --watch-server=https://localhost:8443 --leader-elect=false --service-account-private-key-file=/var/lib/rioos/config/service-account.key --use-service-account-credentials --rioconfig=/var/lib/rioos/config/scheduler.rioconfig

```

**nodelet**

The run in each of the nodes

```
./_outputs/rioos-nodelet --api-server=https://localhost:7443 --watch-server=https://localhost:8443 --service-account-private-key-file=/var/lib/rioos/config/service-account.key --use-service-account-credentials --rioconfig=/var/lib/rioos/config/nodelet.rioconfig -v=4

```

**storlet**

The run in storage server

```
./_outputs/rioos-storlet --api-server=https://localhost:7443 --watch-server=https://localhost:8443 --service-account-private-key-file=/var/lib/rioos/config/service-account.key --use-service-account-credentials --rioconfig=/var/lib/rioos/config/storelet.rioconfig -v=4

```


**prometheus**

Prometheus used to get VM metrics

```
./_outputs/prometheus --config.file="/var/lib/rioos/config/prometheus.yml"

```

*where `--v=4` denotes the log level.*


### Compile from source

```

mkdir -p code/megam/go/src/gitlab.com/rioos

cd code/megam/go/src/gilab.com/rioos

git clone https://gitlab.com/rioos/beedi.git

cd beedi

```

#### build

Useful in development. incremental builds.

```
make

```

#### test

Does a clean build and test.

```
make test

```

#### clean

Does a clean of the build, by deleting `_outputs` directory.

```
make clean

```

### Documentation

[dev documentation] (https://gitlab.com/rioos/dev)
