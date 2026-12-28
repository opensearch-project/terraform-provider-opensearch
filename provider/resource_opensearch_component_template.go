package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	elastic7 "github.com/olivere/elastic/v7"
	"github.com/olivere/elastic/v7/uritemplates"
)

func resourceOpensearchComponentTemplate() *schema.Resource {
	return &schema.Resource{
		Create: resourceOpensearchComponentTemplateCreate,
		Read:   resourceOpensearchComponentTemplateRead,
		Update: resourceOpensearchComponentTemplateUpdate,
		Delete: resourceOpensearchComponentTemplateDelete,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				ForceNew:    true,
				Required:    true,
				Description: "Name of the component template to create.",
			},
			"body": {
				Type:             schema.TypeString,
				Required:         true,
				DiffSuppressFunc: diffSuppressComponentTemplate,
				ValidateFunc:     validation.StringIsJSON,
				Description:      "The JSON body of the template.",
			},
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "Component templates are building blocks for constructing index templates that specify index mappings, settings, and aliases. You cannot directly apply a component template to a data stream or index. To be applied, a component template must be included in an index template’s `composed_of` list.",
	}
}

func resourceOpensearchComponentTemplateCreate(d *schema.ResourceData, meta interface{}) error {
	err := resourceOpensearchPutComponentTemplate(d, meta, true)
	if err != nil {
		return err
	}
	d.SetId(d.Get("name").(string))
	return nil
}

func resourceOpensearchComponentTemplateRead(d *schema.ResourceData, meta interface{}) error {
	id := d.Id()

	var result string

	providerConf := meta.(*ProviderConf)
	osClient, err := getClient(providerConf)
	if err != nil {
		return err
	}

	result, err = elastic7GetComponentTemplate(osClient, id)
	if err != nil {
		if elastic7.IsNotFound(err) {
			log.Printf("[WARN] Index template (%s) not found, removing from state", id)
			d.SetId("")
			return nil
		}

		return err
	}

	ds := &resourceDataSetter{d: d}
	ds.set("name", d.Id())
	ds.set("body", result)
	return ds.err
}

func elastic7GetComponentTemplate(client *elastic7.Client, id string) (string, error) {
	path, err := uritemplates.Expand("/_component_template/{name}", map[string]string{"name": id})
	if err != nil {
		return "", err
	}
	res, err := client.PerformRequest(context.TODO(), elastic7.PerformRequestOptions{
		Method: http.MethodGet,
		Path:   path,
	})
	if err != nil {
		return "", err
	}

	// The elastic client omits _meta from its component template type.
	// Keep its handling of template and version, and preserve even an empty _meta object.
	type componentTemplate struct {
		elastic7.IndicesGetComponentTemplate
		Meta json.RawMessage `json:"_meta,omitempty"`
	}
	var result struct {
		ComponentTemplates []struct {
			ComponentTemplate *componentTemplate `json:"component_template"`
		} `json:"component_templates"`
	}
	if err := json.Unmarshal(res.Body, &result); err != nil {
		return "", err
	}
	if len(result.ComponentTemplates) != 1 || result.ComponentTemplates[0].ComponentTemplate == nil {
		return "", fmt.Errorf("expected a single component template for %q", id)
	}

	t := result.ComponentTemplates[0].ComponentTemplate
	tj, err := json.Marshal(t)
	if err != nil {
		return "", err
	}
	return string(tj), nil
}

func resourceOpensearchComponentTemplateUpdate(d *schema.ResourceData, meta interface{}) error {
	return resourceOpensearchPutComponentTemplate(d, meta, false)
}

func resourceOpensearchComponentTemplateDelete(d *schema.ResourceData, meta interface{}) error {
	id := d.Id()

	providerConf := meta.(*ProviderConf)
	osClient, err := getClient(providerConf)
	if err != nil {
		return err
	}

	err = elastic7DeleteComponentTemplate(osClient, id)

	if err != nil {
		return err
	}
	d.SetId("")
	return nil
}

func elastic7DeleteComponentTemplate(client *elastic7.Client, id string) error {
	_, err := client.IndexDeleteComponentTemplate(id).Do(context.TODO())
	return err
}

func resourceOpensearchPutComponentTemplate(d *schema.ResourceData, meta interface{}, create bool) error {
	name := d.Get("name").(string)
	body := d.Get("body").(string)

	providerConf := meta.(*ProviderConf)
	osClient, err := getClient(providerConf)
	if err != nil {
		return err
	}

	err = elastic7PutComponentTemplate(osClient, name, body, create)

	return err
}

func elastic7PutComponentTemplate(client *elastic7.Client, name string, body string, create bool) error {
	_, err := client.IndexPutComponentTemplate(name).BodyString(body).Create(create).Do(context.TODO())
	return err
}
