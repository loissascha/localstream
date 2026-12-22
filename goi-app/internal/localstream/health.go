package localstream

import "fmt"

func (c *Localstream) Health() error {
	resp, err := c.client.Get(fmt.Sprintf("%s/api/health", c.baseAddress))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("request error. Status: %d", resp.StatusCode)
	}
	return nil
}
