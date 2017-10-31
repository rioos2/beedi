package service

type UsableEndpoints struct {
	clientset string
	serviceid string
}

func NewUsableEndpoints(clientset *string, serviceid *string) *UsableEndpoints {
	return &UsableEndPoints{
		clientset: clientset,
		serviceid: serviceid,
	}
}

//default filter by READY enum
func (u *UsableEndpoints) FilterReady(serviceid string) []EndpointAddress {
	als, err := u.clientset.Client.CoreV1().Assemblys().GetServices(serviceid)
	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
	repackedSubsets := RepackSubsets(als.Endpoints)
=======
	/*repackedSubsets := RepackSubsets(als.Endpoints)
>>>>>>> origin/master

	if repackedSubsets != nil {
		return repackedSubsets.ReadyAddress
	}*/

	return nil
}
