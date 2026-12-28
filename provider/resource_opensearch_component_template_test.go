package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	elastic7 "github.com/olivere/elastic/v7"
)

func TestGetComponentTemplateMetadata(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"absent", `{"template":{}}`},
		{"empty", `{"template":{},"_meta":{}}`},
		{"nested", `{"template":{},"_meta":{"owner":"logs","tags":["a","b"],"extra":{"managed":true}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/_component_template/test" {
					http.NotFound(w, r)
					return
				}
				fmt.Fprintf(w, `{"component_templates":[{"name":"test","component_template":%s}]}`, tc.body)
			}))
			defer server.Close()

			client, err := elastic7.NewSimpleClient(elastic7.SetURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			defer client.Stop()

			got, err := elastic7GetComponentTemplate(client, "test")
			if err != nil {
				t.Fatal(err)
			}
			if !diffSuppressComponentTemplate("body", got, tc.body, nil) {
				t.Errorf("unexpected diff after refresh: got %s, want %s", got, tc.body)
			}
		})
	}
}

func TestAccOpensearchComponentTemplate(t *testing.T) {
	provider := Provider()
	diags := provider.Configure(context.Background(), &terraform.ResourceConfig{})
	if diags.HasError() {
		t.Skipf("err: %#v", diags)
	}
	var allowed = true
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			if !allowed {
				t.Skip("/_component_template endpoint only supported on OS >= 2.0.0")
			}
		},
		Providers:    testAccProviders,
		CheckDestroy: testCheckOpensearchComponentTemplateDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOpensearchComponentTemplate,
				Check: resource.ComposeTestCheckFunc(
					testCheckOpensearchComponentTemplateExists("opensearch_component_template.test"),
				),
			},
		},
	})
}

func TestAccOpensearchComponentTemplate_importBasic(t *testing.T) {
	provider := Provider()
	diags := provider.Configure(context.Background(), &terraform.ResourceConfig{})
	if diags.HasError() {
		t.Skipf("err: %#v", diags)
	}
	var allowed = true
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			if !allowed {
				t.Skip("/_component_template endpoint only supported on OS >= 2.0.0")
			}
		},
		Providers:    testAccProviders,
		CheckDestroy: testCheckOpensearchComponentTemplateDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOpensearchComponentTemplate,
			},
			{
				ResourceName:      "opensearch_component_template.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testCheckOpensearchComponentTemplateExists(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("Not found: %s", name)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("No component template ID is set")
		}

		meta := testAccProvider.Meta()

		osClient, err := getClient(meta.(*ProviderConf))
		if err != nil {
			return err
		}

		_, err = osClient.IndexGetComponentTemplate(rs.Primary.ID).Do(context.TODO())

		if err != nil {
			return err
		}

		return nil
	}
}

func testCheckOpensearchComponentTemplateDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opensearch_component_template" {
			continue
		}

		meta := testAccProvider.Meta()

		osClient, err := getClient(meta.(*ProviderConf))
		if err != nil {
			return err
		}

		_, err = osClient.IndexGetComponentTemplate(rs.Primary.ID).Do(context.TODO())

		if err != nil {
			return nil // should be not found error
		}

		return fmt.Errorf("Component template %q still exists", rs.Primary.ID)
	}

	return nil
}

var testAccOpensearchComponentTemplate = `
resource "opensearch_component_template" "test" {
  name = "terraform-test"
  body = <<EOF
{
  "_meta": {
    "owner": "terraform",
    "labels": ["logs", "metrics"],
    "details": { "managed": true }
  },
  "template": {
    "settings": {
      "index": {
        "number_of_shards": 1
      }
    },
    "mappings": {
      "properties": {
        "host_name": {
          "type": "keyword"
        },
        "created_at": {
          "type": "date",
          "format": "EEE MMM dd HH:mm:ss Z yyyy"
        }
      }
    },
    "aliases": {
      "mydata": { }
    }
  }
}
EOF
}
`
