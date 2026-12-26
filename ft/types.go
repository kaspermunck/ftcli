package ft

import "encoding/json"

// Entity-set names. Centralised so the encoding (incl. Danish chars) lives in
// one place and the URL builder handles %-encoding via url.PathEscape.
const (
	EntitySag         = "Sag"
	EntityAktor       = "Aktør"
	EntityAfstemning  = "Afstemning"
	EntityStemme      = "Stemme"
	EntityMode        = "Møde"
	EntityDokument    = "Dokument"
	EntityFil         = "Fil"
	EntityPeriode     = "Periode"
	EntitySagstrin    = "Sagstrin"
	EntitySagAktor    = "SagAktør"
	EntitySagDokument = "SagDokument"
	EntityDokAktor    = "DokumentAktør"
	EntityModeAktor   = "MødeAktør"

	// Reference / lookup tables.
	EntitySagskategori    = "Sagskategori"
	EntitySagsstatus      = "Sagsstatus"
	EntitySagstype        = "Sagstype"
	EntityAktortype       = "Aktørtype"
	EntityDokumenttype    = "Dokumenttype"
	EntityAfstemningstype = "Afstemningstype"
	EntityStemmetype      = "Stemmetype"
	EntityModestatus      = "Mødestatus"
	EntityModetype        = "Mødetype"
)

// Sag is a parliamentary case (lovforslag, beslutningsforslag, forespørgsel, etc.).
// Fields are a superset of what ODA returns; unknown fields are simply ignored.
type Sag struct {
	ID                       int     `json:"id"`
	TypeID                   int     `json:"typeid"`
	KategoriID               *int    `json:"kategoriid,omitempty"`
	StatusID                 *int    `json:"statusid,omitempty"`
	Titel                    string  `json:"titel,omitempty"`
	TitelKort                string  `json:"titelkort,omitempty"`
	Nummer                   string  `json:"nummer,omitempty"`
	Resume                   string  `json:"resume,omitempty"`
	AfstemningsKonklusion    string  `json:"afstemningskonklusion,omitempty"`
	PeriodeID                *int    `json:"periodeid,omitempty"`
	AfgoerelsesResultatKode  string  `json:"afgørelsesresultatkode,omitempty"`
	OpdateringsDato          string  `json:"opdateringsdato,omitempty"`
	StatsbudgetSag           *bool   `json:"statsbudgetsag,omitempty"`
	Begrundelse              string  `json:"begrundelse,omitempty"`
	ParagrafNummer           *int    `json:"paragrafnummer,omitempty"`
	Paragraf                 string  `json:"paragraf,omitempty"`
	AfgoerelsesDato          string  `json:"afgørelsesdato,omitempty"`
	Afgoerelse               string  `json:"afgørelse,omitempty"`
	LovNummer                string  `json:"lovnummer,omitempty"`
	LovNummerDato            string  `json:"lovnummerdato,omitempty"`
	RetsInformationsURL      string  `json:"retsinformationsurl,omitempty"`
	FremsatUnderSagID        *int    `json:"fremsatundersagid,omitempty"`
	DeltUnderSagID           *int    `json:"deltundersagid,omitempty"`

	// Optional expanded relations.
	Sagskategori *Sagskategori `json:"Sagskategori,omitempty"`
	Sagsstatus   *Sagsstatus   `json:"Sagsstatus,omitempty"`
	Sagstype     *Sagstype     `json:"Sagstype,omitempty"`
	Periode      *Periode      `json:"Periode,omitempty"`
	Sagstrin     []Sagstrin    `json:"Sagstrin,omitempty"`
	SagAktor     []SagAktor    `json:"SagAktør,omitempty"`
	SagDokument  []SagDokument `json:"SagDokument,omitempty"`
}

// Aktor is an actor: an MP, minister, party, committee, ministry, etc.
type Aktor struct {
	ID              int    `json:"id"`
	TypeID          int    `json:"typeid"`
	GruppeNavnKort  string `json:"gruppenavnkort,omitempty"`
	Navn            string `json:"navn,omitempty"`
	Fornavn         string `json:"fornavn,omitempty"`
	Efternavn       string `json:"efternavn,omitempty"`
	Biografi        string `json:"biografi,omitempty"`
	PeriodeID       *int   `json:"periodeid,omitempty"`
	OpdateringsDato string `json:"opdateringsdato,omitempty"`
	StartDato       string `json:"startdato,omitempty"`
	SlutDato        string `json:"slutdato,omitempty"`

	Aktortype *Aktortype `json:"Aktørtype,omitempty"`
	Periode   *Periode   `json:"Periode,omitempty"`
}

// Afstemning is a parliamentary voting round.
type Afstemning struct {
	ID              int    `json:"id"`
	Nummer          int    `json:"nummer"`
	Konklusion      string `json:"konklusion,omitempty"`
	Vedtaget        bool   `json:"vedtaget"`
	Kommentar       string `json:"kommentar,omitempty"`
	MoedeID         *int   `json:"mødeid,omitempty"`
	TypeID          int    `json:"typeid"`
	SagstrinID      *int   `json:"sagstrinid,omitempty"`
	OpdateringsDato string `json:"opdateringsdato,omitempty"`

	Afstemningstype *Afstemningstype `json:"Afstemningstype,omitempty"`
	Moede           *Mode            `json:"Møde,omitempty"`
	Sagstrin        *Sagstrin        `json:"Sagstrin,omitempty"`
	Stemme          []Stemme         `json:"Stemme,omitempty"`
}

// Stemme is one MP's vote within an Afstemning.
type Stemme struct {
	ID              int    `json:"id"`
	TypeID          int    `json:"typeid"`
	AfstemningID    int    `json:"afstemningid"`
	AktorID         int    `json:"aktørid"`
	OpdateringsDato string `json:"opdateringsdato,omitempty"`

	Aktor      *Aktor      `json:"Aktør,omitempty"`
	Stemmetype *Stemmetype `json:"Stemmetype,omitempty"`
}

// Mode is a parliamentary meeting (folketingsmøde or udvalgsmøde).
type Mode struct {
	ID                  int    `json:"id"`
	Titel               string `json:"titel,omitempty"`
	Lokale              string `json:"lokale,omitempty"`
	Nummer              string `json:"nummer,omitempty"`
	DagsordenURL        string `json:"dagsordenurl,omitempty"`
	StartTidsBemarkning string `json:"starttidsbemærkning,omitempty"`
	Offentlighedskode   string `json:"offentlighedskode,omitempty"`
	Dato                string `json:"dato,omitempty"`
	StatusID            *int   `json:"statusid,omitempty"`
	TypeID              int    `json:"typeid"`
	PeriodeID           *int   `json:"periodeid,omitempty"`
	OpdateringsDato     string `json:"opdateringsdato,omitempty"`

	Modetype *Modetype `json:"Mødetype,omitempty"`
	Periode  *Periode  `json:"Periode,omitempty"`
}

// Dokument is a document attached to a case/meeting/actor. Files live in Fil.
type Dokument struct {
	ID                int    `json:"id"`
	TypeID            int    `json:"typeid"`
	KategoriID        *int   `json:"kategoriid,omitempty"`
	StatusID          *int   `json:"statusid,omitempty"`
	Offentlighedskode string `json:"offentlighedskode,omitempty"`
	Titel             string `json:"titel,omitempty"`
	Dato              string `json:"dato,omitempty"`
	ModtagelsesDato   string `json:"modtagelsesdato,omitempty"`
	FrigivelsesDato   string `json:"frigivelsesdato,omitempty"`
	OpdateringsDato   string `json:"opdateringsdato,omitempty"`

	Dokumenttype *Dokumenttype `json:"Dokumenttype,omitempty"`
	Fil          []Fil         `json:"Fil,omitempty"`
}

// Fil is a downloadable file attached to a Dokument.
type Fil struct {
	ID              int    `json:"id"`
	DokumentID      int    `json:"dokumentid"`
	Titel           string `json:"titel,omitempty"`
	VersionsDato    string `json:"versionsdato,omitempty"`
	FilURL          string `json:"filurl,omitempty"`
	OpdateringsDato string `json:"opdateringsdato,omitempty"`
	VariantKode     string `json:"variantkode,omitempty"`
	Format          string `json:"format,omitempty"`
}

// Periode is a parliamentary period (samling/valgperiode).
type Periode struct {
	ID              int    `json:"id"`
	StartDato       string `json:"startdato,omitempty"`
	SlutDato        string `json:"slutdato,omitempty"`
	Type            string `json:"type,omitempty"`
	Kode            string `json:"kode,omitempty"`
	Titel           string `json:"titel,omitempty"`
	OpdateringsDato string `json:"opdateringsdato,omitempty"`
}

// Sagstrin is one step in a case's progression (1st reading, committee, etc.).
type Sagstrin struct {
	ID              int    `json:"id"`
	Titel           string `json:"titel,omitempty"`
	Dato            string `json:"dato,omitempty"`
	SagID           int    `json:"sagid"`
	TypeID          int    `json:"typeid"`
	StatusID        *int   `json:"statusid,omitempty"`
	OpdateringsDato string `json:"opdateringsdato,omitempty"`
}

// SagAktor links a case to an actor with a role (e.g. minister, ordfører).
type SagAktor struct {
	ID              int    `json:"id"`
	AktorID         int    `json:"aktørid"`
	SagID           int    `json:"sagid"`
	RolleID         int    `json:"rolleid"`
	OpdateringsDato string `json:"opdateringsdato,omitempty"`

	Aktor *Aktor `json:"Aktør,omitempty"`
}

// SagDokument links a case to one of its documents.
type SagDokument struct {
	ID              int             `json:"id"`
	SagID           int             `json:"sagid"`
	DokumentID      int             `json:"dokumentid"`
	BilagsNummer    json.RawMessage `json:"bilagsnummer,omitempty"`
	FrigivelsesDato string          `json:"frigivelsesdato,omitempty"`
	RolleID         int             `json:"rolleid"`
	OpdateringsDato string          `json:"opdateringsdato,omitempty"`

	Dokument *Dokument `json:"Dokument,omitempty"`
}

// Reference / lookup tables.

type Sagskategori struct {
	ID       int    `json:"id"`
	Kategori string `json:"kategori"`
}

type Sagsstatus struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

type Sagstype struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
}

type Aktortype struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
}

type Dokumenttype struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
}

type Afstemningstype struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
}

type Stemmetype struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
}

type Modetype struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
}
