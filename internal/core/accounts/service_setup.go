package accounts

import "context"

// PrepareInstance decides at every start how a kam without a Root is set up.
func (s Service) PrepareInstance(ctx context.Context) error {
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil || settings.HasRoot {
		return err
	}
	return s.offerSetup(ctx)
}
