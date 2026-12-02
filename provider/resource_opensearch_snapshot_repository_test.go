package provider

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	elastic7 "github.com/olivere/elastic/v7"
)

func TestAccOpensearchSnapshotRepository(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testCheckOpensearchSnapshotRepositoryDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOpensearchSnapshotRepository,
				Check: resource.ComposeTestCheckFunc(
					testCheckOpensearchSnapshotRepositoryExists("opensearch_snapshot_repository.test"),
				),
			},
			{
				// A repository deleted outside Terraform must be dropped from state
				// on refresh and created again, not fail the refresh with a 404.
				PreConfig: func() {
					if err := testDeleteOpensearchSnapshotRepository("terraform-test"); err != nil {
						t.Fatalf("deleting the repository outside Terraform: %v", err)
					}
				},
				Config: testAccOpensearchSnapshotRepository,
				Check: resource.ComposeTestCheckFunc(
					testCheckOpensearchSnapshotRepositoryExists("opensearch_snapshot_repository.test"),
				),
			},
		},
	})
}

func testDeleteOpensearchSnapshotRepository(name string) error {
	client, err := getClient(testAccProvider.Meta().(*ProviderConf))
	if err != nil {
		return err
	}
	_, err = client.SnapshotDeleteRepository(name).Do(context.TODO())
	return err
}

func TestAccOpensearchSnapshotRepository_importBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testCheckOpensearchSnapshotRepositoryDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOpensearchSnapshotRepository,
			},
			{
				ResourceName:      "opensearch_snapshot_repository.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testCheckOpensearchSnapshotRepositoryExists(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("Not found: %s", name)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("No snapshot repository ID is set")
		}

		meta := testAccProvider.Meta()

		var err error
		client, err := getClient(meta.(*ProviderConf))
		if err != nil {
			return err
		}
		_, err = client.SnapshotGetRepository(rs.Primary.ID).Do(context.TODO())

		if err != nil {
			return err
		}

		return nil
	}
}

func testCheckOpensearchSnapshotRepositoryDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opensearch_snapshot_repository" {
			continue
		}

		meta := testAccProvider.Meta()

		var err error
		client, err := getClient(meta.(*ProviderConf))
		if err != nil {
			return err
		}
		_, err = client.SnapshotGetRepository(rs.Primary.ID).Do(context.TODO())

		if elastic7.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}

		return fmt.Errorf("Snapshot repository %q still exists", rs.Primary.ID)
	}

	return nil
}

var testAccOpensearchSnapshotRepository = `
resource "opensearch_snapshot_repository" "test" {
  name = "terraform-test"
  type = "fs"

  settings = {
    location = "/tmp/opensearch"
  }
}
`
