/*
Copyright 2014 The Rioos Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package versioned

import (
	"encoding/json"
	"fmt"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer/streaming"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	"strings"
	//"strconv"
)

// Decoder implements the watch.Decoder interface for io.ReadClosers that
// have contents which consist of a series of watchEvent objects encoded
// with the given streaming decoder. The internal objects will be then
// decoded by the embedded decoder.
type Decoder struct {
	decoder         streaming.Decoder
	embeddedDecoder runtime.Decoder
}

// NewDecoder creates an Decoder for the given writer and codec.
func NewDecoder(decoder streaming.Decoder, embeddedDecoder runtime.Decoder) *Decoder {
	return &Decoder{
		decoder:         decoder,
		embeddedDecoder: embeddedDecoder,
	}
}

// Decode blocks until it can return the next object in the reader. Returns an error
// if the reader is closed or an object can't be decoded.
func (d *Decoder) Decode() (watch.EventType, runtime.Object, error) {
	var got metav1.WatchEvent
	res, _, err := d.decoder.Decode(nil, &got)
	if err != nil {
		return "", nil, err
	}

	var dat map[string]interface{}

	if err := json.Unmarshal(got.Object.Raw, &dat); err != nil {
		return "", nil, fmt.Errorf("unable to decode to metav1.Event")
	}

	typemeta := dat["type_meta"].(map[string]interface{})
	//dat["id"] = strconv.FormatFloat(dat["id"].(float64), 'f', 6, 64)
	dat["kind"] = typemeta["kind"].(string)
	dat["api_version"] = typemeta["api_version"].(string)
	got.Type = toRioType(got.Type)

	mapB, _ := json.Marshal(dat)

	if res != &got {
		return "", nil, fmt.Errorf("unable to decode to metav1.Event")
	}
	gotType := strings.Replace(got.Type, "\"", "", -1)

	switch gotType {
	case string(watch.Added), string(watch.Modified), string(watch.Deleted), string(watch.Error):
	default:
		return "", nil, fmt.Errorf("got invalid watch event type: %v", gotType)
	}

	//obj, err := runtime.Decode(d.embeddedDecoder, got.Object.Raw)
	obj, err := runtime.Decode(d.embeddedDecoder, mapB)
	if err != nil {
		return "", nil, fmt.Errorf("unable to decode watch event: %v", err)
	}
	return watch.EventType(gotType), obj, nil
}

// Postgres default action trigger values INSERT,UPDATE,DELETE,TRUNCATE
func toRioType(action string) string {
	switch action {
	case "\"INSERT\"", "INSERT":
		return "ADDED"
	case "\"UPDATE\"", "UPDATE":
		return "MODIFIED"
	case "\"DELETE\"", "DELETE":
		return "DELETE"
	}
	return action
}

// Close closes the underlying r.
func (d *Decoder) Close() {
	d.decoder.Close()
}
