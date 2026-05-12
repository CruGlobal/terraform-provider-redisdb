package provider

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/mediocregopher/radix/v4"
)

func TestAccResourceHash_basic(t *testing.T) {
	hashKey := fmt.Sprintf("testacc:resource:hash:basic-%s", acctest.RandString(5))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { preCheck(t) },
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		CheckDestroy:             testAccResourceHashDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceHash_basic(hashKey),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("redisdb_hash.basic", "key", hashKey),
					resource.TestCheckResourceAttr("redisdb_hash.basic", "hash.%", "2"),
					resource.TestCheckResourceAttr("redisdb_hash.basic", "hash.key", "value"),
					resource.TestCheckResourceAttr("redisdb_hash.basic", "hash.foo", "bar"),
				),
			},
			{
				ResourceName:      "redisdb_hash.basic",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccResourceHashDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "redisdb_hash" {
			continue
		}
		var exists bool
		if err := testClient.Do(context.Background(), radix.Cmd(&exists, "EXISTS", rs.Primary.ID)); err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("Hash %q still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccResourceHash_basic(key string) string {
	return fmt.Sprintf(`
resource "redisdb_hash" "basic" {
  key = %q
  hash = {
    key = "value"
    foo = "bar"
  }
}
`, key)
}
