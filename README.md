RIO/OS Core : Code name: `beedi`
====

This repository comprises of the following daemons.

- `controller-manager`
- `scheduler`
- `executor`
- `gulp`
- `nodelet`
- `storlet`

### Requirements


[Golang 1.9 > +](http://www.golang.org/dl)


## Running

You need the api server(insecure port `9636`, secure `6443`) running.

The certificates are needed [`ca.crt, ca.key, service-account.crt, service_account.key, api-server.crt, api-server.key`] in directory `/var/lib/rioos/cache/keys`

Read the design documentation for information about the certificate keys.

###

**controller-manager**

A controller manager that interfaces with the api-server

```
./_outputs/rioos-controller-manager --api-server=http://192.168.2.4:9636 --v=4

```

**scheduler**

A scheduler that scheduler the request in the node.

```
_outputs/rioos-scheduler --api-server=https://192.168.1.8:6443 --v=3

```

**nodelet**

The run in each of the nodes

```
./_outputs/rioos-nodelet --api-servers=http://localhost:9636 --v=4

```

**storlet**

The run in each of the nodes

```
./_outputs/rioos-storlet --api-server=http://localhost:9636 --v=4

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

make test

```

### Documentation

[dev documentation] (https://gitlab.com/rioos/dev)
