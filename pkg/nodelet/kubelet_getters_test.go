/*
Copyright 2016 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package nodelet
/*
import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNodeletDirs(t *testing.T) {
	testNodelet := newTestNodelet(t, false )
	defer testNodelet.Cleanup()
	nodelet := testNodelet.nodelet
	root := nodelet.rootDirectory

	var exp, got string

	got = nodelet.getPodsDir()
	exp = filepath.Join(root, "pods")
	assert.Equal(t, exp, got)

	got = nodelet.getPluginsDir()
	exp = filepath.Join(root, "plugins")
	assert.Equal(t, exp, got)

	got = nodelet.getPluginDir("foobar")
	exp = filepath.Join(root, "plugins/foobar")
	assert.Equal(t, exp, got)

	got = nodelet.getPodDir("abc123")
	exp = filepath.Join(root, "pods/abc123")
	assert.Equal(t, exp, got)

	got = nodelet.getPodVolumesDir("abc123")
	exp = filepath.Join(root, "pods/abc123/volumes")
	assert.Equal(t, exp, got)

	got = nodelet.getPodVolumeDir("abc123", "plugin", "foobar")
	exp = filepath.Join(root, "pods/abc123/volumes/plugin/foobar")
	assert.Equal(t, exp, got)

	got = nodelet.getPodPluginsDir("abc123")
	exp = filepath.Join(root, "pods/abc123/plugins")
	assert.Equal(t, exp, got)

	got = nodelet.getPodPluginDir("abc123", "foobar")
	exp = filepath.Join(root, "pods/abc123/plugins/foobar")
	assert.Equal(t, exp, got)

	got = nodelet.getPodContainerDir("abc123", "def456")
	exp = filepath.Join(root, "pods/abc123/containers/def456")
	assert.Equal(t, exp, got)
}

func TestNodeletDirsCompat(t *testing.T) {
	testNodelet := newTestNodelet(t, false )
	defer testNodelet.Cleanup()
	nodelet := testNodelet.nodelet
	root := nodelet.rootDirectory
	require.NoError(t, os.MkdirAll(root, 0750), "can't mkdir(%q)", root)

	// Old-style pod dir.
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/oldpod", root), 0750), "can't mkdir(%q)", root)

	// New-style pod dir.
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/pods/newpod", root), 0750), "can't mkdir(%q)", root)

	// Both-style pod dir.
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/bothpod", root), 0750), "can't mkdir(%q)", root)
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/pods/bothpod", root), 0750), "can't mkdir(%q)", root)

	assert.Equal(t, filepath.Join(root, "oldpod"), nodelet.getPodDir("oldpod"))
	assert.Equal(t, filepath.Join(root, "pods/newpod"), nodelet.getPodDir("newpod"))
	assert.Equal(t, filepath.Join(root, "pods/bothpod"), nodelet.getPodDir("bothpod"))
	assert.Equal(t, filepath.Join(root, "pods/neitherpod"), nodelet.getPodDir("neitherpod"))

	root = nodelet.getPodDir("newpod")

	// Old-style container dir.
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/oldctr", root), 0750), "can't mkdir(%q)", root)

	// New-style container dir.
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/containers/newctr", root), 0750), "can't mkdir(%q)", root)

	// Both-style container dir.
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/bothctr", root), 0750), "can't mkdir(%q)", root)
	require.NoError(t, os.MkdirAll(fmt.Sprintf("%s/containers/bothctr", root), 0750), "can't mkdir(%q)", root)

	assert.Equal(t, filepath.Join(root, "oldctr"), nodelet.getPodContainerDir("newpod", "oldctr"))
	assert.Equal(t, filepath.Join(root, "containers/newctr"), nodelet.getPodContainerDir("newpod", "newctr"))
	assert.Equal(t, filepath.Join(root, "containers/bothctr"), nodelet.getPodContainerDir("newpod", "bothctr"))
	assert.Equal(t, filepath.Join(root, "containers/neitherctr"), nodelet.getPodContainerDir("newpod", "neitherctr"))
}
*/
