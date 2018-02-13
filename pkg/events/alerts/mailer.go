package alerts

import (
	"fmt"
	"github.com/golang/glog"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	"net/mail"
	"net/smtp"
	"strings"
)

const (
	LAUNCHED EventAction = iota
	DESTROYED
	STATUS
	DEDUCT
	ONBOARD
	ACCESS
	RESET
	INVITE
	DESCRIPTION
	RUNNING
	NOTIFY
	FAILURE
)

var Mailer map[string]string

type Notifier interface {
	Notify(eva EventAction, edata EventData) error
	satisfied(eva EventAction) bool
}

// Extra information about an event.
type EventData struct {
	M map[string]string
	D []string
	B []byte
}

type EventAction int

func (v *EventAction) String() string {
	switch *v {
	case LAUNCHED:
		return "launched"
	case DESTROYED:
		return "destroyed"
	case STATUS:
		return "status"
	case DEDUCT:
		return "deduct"
	case ONBOARD:
		return "onboard"
	case ACCESS:
		return "security"
	case RESET:
		return "reset"
	case INVITE:
		return "invite"
	case DESCRIPTION:
		return "description"
	case NOTIFY:
		return "notify"
	case RUNNING:
		return "running"
	case FAILURE:
		return "failure"
	default:
		return "arrgh"
	}
}

type mailer struct {
	username string
	password string
	identity string
	domain   string
	sender   string
	nilavu   string
	logo     string
	home     string
	dir      string
}

func NewMailer(m map[string]string, n map[string]string) Notifier {
	mg := &mailer{
		username: m[constants.USERNAME],
		password: m[constants.PASSWORD],
		identity: m[constants.IDENTITY],
		sender:   m[constants.SENDER],
		domain:   m[constants.DOMAIN],
		nilavu:   n[constants.NILAVU],
		logo:     n[constants.LOGO],
		home:     n[constants.HOME],
		dir:      n[constants.DIR],
	}
	mg.makeGlobal()
	return mg
}

func (m *mailer) makeGlobal() {
	mm := make(map[string]string, 0)
	mm[constants.USERNAME] = m.username
	mm[constants.PASSWORD] = m.password
	mm[constants.IDENTITY] = m.identity
	mm[constants.SENDER] = m.sender
	mm[constants.DOMAIN] = m.domain
	mm[constants.NILAVU] = m.nilavu
	mm[constants.LOGO] = m.logo
	mm[constants.HOME] = m.home
	mm[constants.DIR] = m.dir
	Mailer = mm
}

func (m *mailer) satisfied(eva EventAction) bool {
	if eva == STATUS {
		return false
	}
	return true
}

func (m *mailer) Notify(eva EventAction, edata EventData) error {
	if !m.satisfied(eva) {
		return nil
	}
	edata.M[constants.NILAVU] = m.nilavu
	edata.M[constants.LOGO] = m.logo

	if edata.M[constants.SECRET_ID] != "" {
		// https://rio.console.xyz:8000/login?redirectTo=/env/infra/secrets/:id
		edata.M[constants.SECRET_URL] = fmt.Sprintf("%s%s%s", m.nilavu, constants.SecretURLPrefix, edata.M[constants.SECRET_ID])
	}

	if edata.M[constants.EMAIL] == "" {
		return fmt.Errorf("sender email empty")
	}
	bdy, err := body(eva.String(), edata.M, m.dir)
	if err != nil {
		return err
	}

	if len(edata.B) > 0 {
		return m.SendWithAttachment(edata, bdy, subject(eva))
	}
	return m.Send(bdy, "", subject(eva), edata.M[constants.EMAIL])
}

func (m *mailer) SendWithAttachment(edata EventData, bdy, subject string) error {
	glog.Infof("send mail with attachment")
	var addr string
	receiver := edata.M[constants.EMAIL]

	domain := strings.Split(m.domain, ":")
	if len(domain) < 2 || domain[1] == "" {
		addr = m.domain + ":587"
	} else {
		addr = m.domain
	}

	mailer := NewHTMLMessage(subject, bdy)
	mailer.From = mail.Address{Name: m.identity, Address: m.sender}
	mailer.To = []string{receiver}
	if len(edata.B) > 0 {
		// add attachments
		glog.Infof("attachment file %v", fileName(edata))

		filepath, err := writeFile(edata.B, fileNameWithUnique(edata))
		if err != nil {
			glog.V(4).Infof("err write file %v", err)
			return err
		}

		defer remove(filepath)
		if err := mailer.Attach(filepath); err != nil {
			return err
		}
	}

	auth := smtp.PlainAuth(m.identity, m.username, m.password, m.domain)
	if err := Send(addr, auth, mailer); err != nil {
		glog.Infof("Failed to send mail %v", err)
		return err
	}

	glog.Infof("Mailgun sent to %v", receiver)
	return nil
}

func (m *mailer) Send(bdy string, sender string, subject string, receiver string) error {
	var addr string
	if len(strings.TrimSpace(sender)) <= 0 {
		sender = m.sender
	}

	domain := strings.Split(m.domain, ":")
	if len(domain) < 2 || domain[1] == "" {
		addr = m.domain + ":587"
	} else {
		addr = m.domain
	}

	mailer := NewHTMLMessage(subject, bdy)
	mailer.From = mail.Address{Name: m.identity, Address: sender}
	mailer.To = []string{receiver}

	auth := smtp.PlainAuth(m.identity, m.username, m.password, m.domain)
	if err := Send(addr, auth, mailer); err != nil {
		return err
	}

	glog.Infof("Mailgun sent from %s ==> to %v", sender, receiver)
	return nil
}

func subject(eva EventAction) string {
	var sub string
	switch eva {
	case ONBOARD:
		sub = "Ahoy. Welcome aboard!"
	case ACCESS:
		sub = "Ahoy Get access instruction inside!"
	case RESET:
		sub = "You have fat finger.!"
	case INVITE:
		sub = "Lets party!"
	case LAUNCHED:
		sub = "Up!"
	case RUNNING:
		sub = "Ahoy! Your application is running "
	case DESTROYED:
		sub = "Nuked"
	case FAILURE:
		sub = "Your application failure"
	default:
		break
	}
	return sub
}
