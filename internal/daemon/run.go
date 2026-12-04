package daemon

type Daemon struct {
	// deps or whatever
}

func NewDaemon(deps *Deps) (*Daemon, error) {
	// pass the deps and set defaults
	return &Daemon{}, nil
}

func (d *Daemon) Run() error {
	// TODO: run every component in an err group,
	// return it's error
	return nil
}
