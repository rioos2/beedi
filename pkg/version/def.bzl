# Implements hack/lib/version.sh's rioos::version::ldflags() for Bazel.
def version_x_defs():
  # This should match the list of packages in rioos::version::ldflag
  stamp_pkgs = [
      "gitlab.com/rioos/beedi/pkg/version",
      # In hack/lib/version.sh, this has a vendor/ prefix. That isn't needed here?
      "gitlab.com/rioos/beedi/rio.io/client-go/pkg/version",
      ]
  # This should match the list of vars in rioos::version::ldflags
  # It should also match the list of vars set in hack/print-workspace-status.sh.
  stamp_vars = [
      "buildDate",
      "gitCommit",
      "gitMajor",
      "gitMinor",
      "gitTreeState",
      "gitVersion",
  ]
  # Generate the cross-product.
  x_defs = {}
  for pkg in stamp_pkgs:
    for var in stamp_vars:
      x_defs["%s.%s" % (pkg, var)] = "{%s}" % var
  return x_defs
