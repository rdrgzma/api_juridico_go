package mni

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"app/juridico/cnj"
	"app/juridico/domain"
	"app/juridico/fontes/datajud"
)

var (
	regexOABInscricao = regexp.MustCompile(`(?i)^([A-Z]{2})\s*0*(\d+[A-Z]?)$|^0*(\d+[A-Z]?)\s*[/\- ]?\s*([A-Z]{2})$`)
	tpuClasses        = map[string]string{
		"7":     "Procedimento Comum Cível",
		"22":    "Mandado de Segurança Cível",
		"65":    "Ação Civil Pública",
		"110":   "Habeas Corpus",
		"156":   "Cumprimento de Sentença",
		"159":   "Cumprimento de Sentença contra a Fazenda Pública",
		"172":   "Busca e Apreensão em Alienação Fiduciária",
		"202":   "Agravo de Instrumento",
		"198":   "Apelação Cível",
		"436":   "Procedimento do Juizado Especial Cível",
		"985":   "Ação Trabalhista - Rito Ordinário",
		"1116":  "Execução Fiscal",
		"1125":  "Ação Trabalhista - Rito Sumaríssimo",
		"12154": "Execução de Título Extrajudicial",
		"14695": "Procedimento do Juizado Especial da Fazenda Pública",
	}
	tpuMovimentos = map[string]string{
		"26":    "Distribuição",
		"36":    "Redistribuição",
		"51":    "Conclusão",
		"60":    "Expedição de documento",
		"85":    "Petição juntada",
		"123":   "Remessa",
		"132":   "Recebimento",
		"193":   "Julgamento / Sentença",
		"246":   "Proferida sentença",
		"581":   "Juntada de documento",
		"848":   "Trânsito em julgado",
		"970":   "Audiência designada",
		"1061":  "Disponibilização no Diário da Justiça Eletrônico",
		"11010": "Despacho de mero expediente",
		"12164": "Decisão interlocutória",
		"12200": "Expedida/certificada a intimação eletrônica",
	}
)

type mniOrgaoJulgador struct {
	CodigoOrgao string `xml:"codigoOrgao,attr"`
	NomeOrgao   string `xml:"nomeOrgao,attr"`
}

type mniAssuntoLocal struct {
	CodigoAssunto string `xml:"codigoAssunto,attr"`
	Descricao     string `xml:"descricao,attr"`
}

type mniAssunto struct {
	Principal      string          `xml:"principal,attr"`
	CodigoNacional string          `xml:"codigoNacional,attr"`
	Descricao      string          `xml:"descricao"`
	AssuntoLocal   mniAssuntoLocal `xml:"assuntoLocal"`
}

type mniAdvogado struct {
	Nome              string `xml:"nome,attr"`
	Inscricao         string `xml:"inscricao,attr"`
	TipoRepresentante string `xml:"tipoRepresentante,attr"`
}

type mniPessoa struct {
	Nome      string `xml:"nome,attr"`
	Documento string `xml:"numeroDocumentoPrincipal,attr"`
}

type mniParte struct {
	Pessoa          mniPessoa     `xml:"pessoa"`
	Advogados       []mniAdvogado `xml:"advogado"`
	Representantes  []mniAdvogado `xml:"representanteProcessual"`
}

type mniPolo struct {
	TipoPolo string     `xml:"polo,attr"`
	Partes   []mniParte `xml:"parte"`
}

type mniMovimentoNacional struct {
	CodigoNacional string   `xml:"codigoNacional,attr"`
	Complementos   []string `xml:"complemento"`
}

type mniMovimentoLocal struct {
	CodigoMovimento string `xml:"codigoMovimento,attr"`
	Descricao       string `xml:"descricao,attr"`
}

type mniMovimento struct {
	DataHora          string               `xml:"dataHora,attr"`
	IDMovimento       string               `xml:"identificadorMovimento,attr"`
	Complementos      []string             `xml:"complemento"`
	MovimentoNacional mniMovimentoNacional `xml:"movimentoNacional"`
	MovimentoLocal    mniMovimentoLocal    `xml:"movimentoLocal"`
}

type mniDadosBasicos struct {
	Numero           string           `xml:"numero,attr"`
	ClasseProcessual string           `xml:"classeProcessual,attr"`
	CodigoLocalidade string           `xml:"codigoLocalidade,attr"`
	DataAjuizamento  string           `xml:"dataAjuizamento,attr"`
	NivelSigilo      string           `xml:"nivelSigilo,attr"`
	ValorCausa       string           `xml:"valorCausa"`
	OrgaoJulgador    mniOrgaoJulgador `xml:"orgaoJulgador"`
	Assuntos         []mniAssunto     `xml:"assunto"`
	Polos            []mniPolo        `xml:"polo"`
}

type mniProcessoJudicial struct {
	DadosBasicos mniDadosBasicos `xml:"dadosBasicos"`
	Movimentos   []mniMovimento  `xml:"movimento"`
}

type mniConsultarProcessoResp struct {
	Sucesso  string               `xml:"sucesso"`
	Mensagem string               `xml:"mensagem"`
	Processo *mniProcessoJudicial `xml:"processo"`
}

type mniSOAPFault struct {
	FaultCode   string `xml:"faultcode"`
	FaultString string `xml:"faultstring"`
}

// ParseConsultarProcessoXML decodifica a resposta SOAP MNI 2.2.2 (independente de prefixos de namespace do eproc ou PJe).
func ParseConsultarProcessoXML(rawXML []byte, procCNJ *cnj.ProcessoCNJ, grauPadrao string) (proc *domain.Processo, naoEncontrado bool, err error) {
	if len(bytes.TrimSpace(rawXML)) == 0 {
		return nil, false, errors.New("resposta vazia do WebService MNI")
	}

	dec := xml.NewDecoder(bytes.NewReader(rawXML))
	var (
		fault *mniSOAPFault
		resp  *mniConsultarProcessoResp
	)

	for {
		tok, errTok := dec.Token()
		if errTok != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		local := se.Name.Local
		switch {
		case strings.EqualFold(local, "Fault"):
			var f mniSOAPFault
			if decErr := dec.DecodeElement(&f, &se); decErr == nil {
				fault = &f
			}
		case strings.EqualFold(local, "consultarProcessoResposta") || strings.EqualFold(local, "consultarProcessoResponse"):
			var r mniConsultarProcessoResp
			if decErr := dec.DecodeElement(&r, &se); decErr == nil {
				resp = &r
			}
		}
	}

	if fault != nil {
		msg := strings.TrimSpace(fault.FaultString)
		if msg == "" {
			msg = strings.TrimSpace(fault.FaultCode)
		}
		if ehMensagemNaoEncontrado(msg) {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("SOAP Fault MNI: %s", msg)
	}

	if resp == nil {
		return nil, false, errors.New("envelope XML retornado pelo tribunal não contém consultarProcessoResposta MNI 2.2.2")
	}

	sucesso := strings.EqualFold(strings.TrimSpace(resp.Sucesso), "true") || strings.TrimSpace(resp.Sucesso) == "1"
	msg := strings.TrimSpace(resp.Mensagem)

	if !sucesso && resp.Processo == nil {
		if ehMensagemNaoEncontrado(msg) {
			return nil, true, nil
		}
		if msg == "" {
			msg = "consulta recusada pelo WebService MNI do tribunal"
		}
		return nil, false, errors.New(msg)
	}

	if resp.Processo == nil {
		return nil, true, nil
	}

	return converterProcessoMNI(resp.Processo, procCNJ, grauPadrao), false, nil
}

func ehMensagemNaoEncontrado(msg string) bool {
	m := strings.ToLower(msg)
	return strings.Contains(m, "não encontrado") ||
		strings.Contains(m, "nao encontrado") ||
		strings.Contains(m, "inexistente") ||
		strings.Contains(m, "nenhum processo")
}

func converterProcessoMNI(p *mniProcessoJudicial, procCNJ *cnj.ProcessoCNJ, grauPadrao string) *domain.Processo {
	dbas := p.DadosBasicos
	orgao := strings.TrimSpace(dbas.OrgaoJulgador.NomeOrgao)

	classe := strings.TrimSpace(dbas.ClasseProcessual)
	if descClasse, ok := tpuClasses[classe]; ok {
		classe = descClasse
	} else if classe != "" && apenasDigitosStr(classe) {
		classe = "Classe CNJ " + classe
	}

	assunto := ""
	for _, a := range dbas.Assuntos {
		cand := strings.TrimSpace(a.AssuntoLocal.Descricao)
		if cand == "" {
			cand = strings.TrimSpace(a.Descricao)
		}
		if cand == "" && a.CodigoNacional != "" {
			cand = "Assunto CNJ " + strings.TrimSpace(a.CodigoNacional)
		}
		if cand != "" {
			assunto = cand
			if strings.EqualFold(a.Principal, "true") || a.Principal == "1" {
				break
			}
		}
	}

	var valorCausa *float64
	if rawVal := strings.TrimSpace(strings.ReplaceAll(dbas.ValorCausa, ",", ".")); rawVal != "" {
		if v, err := strconv.ParseFloat(rawVal, 64); err == nil && v >= 0 {
			valorCausa = &v
		}
	}

	var dataAjuizamento *time.Time
	if t, ok := datajud.ParseDataDataJud(strings.TrimSpace(dbas.DataAjuizamento)); ok {
		dataAjuizamento = &t
	}

	var (
		todasPartes []domain.Parte
		ativos      []domain.Parte
		passivos    []domain.Parte
		terceiros   []domain.Parte
		advMap      = make(map[string]domain.Advogado)
		advList     []domain.Advogado
	)

	for _, poloXML := range dbas.Polos {
		poloDomain := mapearPoloMNI(poloXML.TipoPolo)
		for _, pt := range poloXML.Partes {
			nomeParte := strings.TrimSpace(pt.Pessoa.Nome)
			if nomeParte == "" {
				continue
			}
			var advsParte []domain.Advogado
			todosRep := append([]mniAdvogado{}, pt.Advogados...)
			todosRep = append(todosRep, pt.Representantes...)
			for _, rep := range todosRep {
				if rep.TipoRepresentante != "" && !strings.EqualFold(rep.TipoRepresentante, "A") && rep.Inscricao == "" {
					continue
				}
				nomeAdv := strings.TrimSpace(rep.Nome)
				if nomeAdv == "" {
					continue
				}
				uf, num, fmtOAB := parseOABInscricao(rep.Inscricao)
				adv := domain.Advogado{
					Nome:      nomeAdv,
					OABUF:     uf,
					OABNumero: num,
					OAB:       fmtOAB,
				}
				advsParte = append(advsParte, adv)
				chaveAdv := strings.ToUpper(nomeAdv + "|" + fmtOAB)
				if _, ja := advMap[chaveAdv]; !ja {
					advMap[chaveAdv] = adv
					advList = append(advList, adv)
				}
			}

			parteObj := domain.Parte{
				Nome:      nomeParte,
				Polo:      poloDomain,
				Advogados: advsParte,
			}
			todasPartes = append(todasPartes, parteObj)
			switch poloDomain {
			case domain.PoloAtivo:
				ativos = append(ativos, parteObj)
			case domain.PoloPassivo:
				passivos = append(passivos, parteObj)
			default:
				terceiros = append(terceiros, parteObj)
			}
		}
	}

	linkTribunal := cnj.GerarLinkTribunal(procCNJ.Formatado, procCNJ.Tribunal, grauPadrao, procCNJ.OrigemCodigo)

	movimentacoes := make([]domain.Movimentacao, 0, len(p.Movimentos))
	for idx, m := range p.Movimentos {
		dt, okDt := datajud.ParseDataDataJud(strings.TrimSpace(m.DataHora))
		df := ""
		if okDt {
			df = dt.Format("02/01/2006 15:04")
		}

		desc := strings.TrimSpace(m.MovimentoLocal.Descricao)
		if desc == "" && m.MovimentoNacional.CodigoNacional != "" {
			cod := strings.TrimSpace(m.MovimentoNacional.CodigoNacional)
			if nomeTPU, ok := tpuMovimentos[cod]; ok {
				desc = nomeTPU
			} else {
				desc = "Movimento CNJ " + cod
			}
		}

		var comps []string
		for _, c := range m.Complementos {
			if ct := strings.TrimSpace(c); ct != "" {
				comps = append(comps, ct)
			}
		}
		for _, c := range m.MovimentoNacional.Complementos {
			if ct := strings.TrimSpace(c); ct != "" {
				comps = append(comps, ct)
			}
		}
		compFinal := strings.Join(comps, " — ")
		if desc == "" && compFinal != "" {
			desc = compFinal
			compFinal = ""
		}
		if desc == "" {
			desc = "Andamento processual"
		}

		idExt := strings.TrimSpace(m.IDMovimento)
		if idExt != "" {
			idExt = "mni-" + idExt
		} else {
			idExt = fmt.Sprintf("mni-%s-%d-%s", strings.TrimSpace(m.DataHora), idx, desc[:min(24, len(desc))])
		}

		movimentacoes = append(movimentacoes, domain.Movimentacao{
			Data:          dt,
			DataFormatada: df,
			Tipo:          classificarTipoMovMNI(desc + " " + compFinal),
			Descricao:     desc,
			Complemento:   compFinal,
			Orgao:         orgao,
			Fonte:         string(domain.FonteMNI),
			Link:          linkTribunal,
			IDExterno:     idExt,
		})
	}

	sort.SliceStable(movimentacoes, func(i, j int) bool {
		return movimentacoes[i].Data.After(movimentacoes[j].Data)
	})

	if dataAjuizamento == nil && len(movimentacoes) > 0 {
		ultima := movimentacoes[len(movimentacoes)-1]
		if !ultima.Data.IsZero() {
			tCopy := ultima.Data
			dataAjuizamento = &tCopy
		}
	}

	var dataUltima, dataUltimaFmt string
	if len(movimentacoes) > 0 && !movimentacoes[0].Data.IsZero() {
		dataUltima = movimentacoes[0].Data.Format("2006-01-02")
		dataUltimaFmt = movimentacoes[0].Data.Format("02/01/2006")
	}

	if ativos == nil {
		ativos = []domain.Parte{}
	}
	if passivos == nil {
		passivos = []domain.Parte{}
	}
	if terceiros == nil {
		terceiros = []domain.Parte{}
	}
	if advList == nil {
		advList = []domain.Advogado{}
	}

	polos := domain.Polos{
		Ativo:     ativos,
		Passivo:   passivos,
		Terceiros: terceiros,
	}

	out := &domain.Processo{
		Numero:                          procCNJ.Formatado,
		NumeroDigitos:                   procCNJ.Digitos,
		Titulo:                          montarTituloMNI(polos),
		Tribunal:                        procCNJ.Tribunal,
		Segmento:                        procCNJ.NomeSegmento,
		Grau:                            grauPadrao,
		Classe:                          classe,
		Assunto:                         assunto,
		OrgaoJulgador:                   orgao,
		Link:                            linkTribunal,
		ValorCausa:                      valorCausa,
		ValorCausaFormatado:             datajud.FormatarDinheiroBR(valorCausa),
		DataAjuizamento:                 dataAjuizamento,
		DataUltimaMovimentacao:          dataUltima,
		DataUltimaMovimentacaoFormatada: dataUltimaFmt,
		Partes:                          todasPartes,
		Polos:                           polos,
		Advogados:                       advList,
		Movimentacoes:                   movimentacoes,
		Publicacoes:                     []domain.Publicacao{},
		Fontes:                          []string{string(domain.FonteMNI)},
		Totais: domain.Totais{
			Partes:        len(todasPartes),
			Advogados:     len(advList),
			Movimentacoes: len(movimentacoes),
			Publicacoes:   0,
		},
	}
	if dataAjuizamento != nil {
		out.DataAjuizamentoFormatada = dataAjuizamento.Format("02/01/2006")
	}
	return out
}

func mapearPoloMNI(cod string) domain.Polo {
	switch strings.ToUpper(strings.TrimSpace(cod)) {
	case "AT":
		return domain.PoloAtivo
	case "PA":
		return domain.PoloPassivo
	default:
		return domain.PoloTerceiro
	}
}

func parseOABInscricao(raw string) (uf, num, formatada string) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if s == "" {
		return "", "", ""
	}
	if m := regexOABInscricao.FindStringSubmatch(s); len(m) == 5 {
		if m[1] != "" {
			uf, num = m[1], m[2]
		} else {
			num, uf = m[3], m[4]
		}
		return uf, num, fmt.Sprintf("OAB/%s %s", uf, num)
	}
	return "", s, s
}

func classificarTipoMovMNI(texto string) string {
	l := strings.ToLower(texto)
	switch {
	case strings.Contains(l, "sentença") || strings.Contains(l, "sentenca") || strings.Contains(l, "julgamento"):
		return string(domain.TipoSentenca)
	case strings.Contains(l, "decisão") || strings.Contains(l, "decisao") || strings.Contains(l, "liminar"):
		return string(domain.TipoDecisao)
	case strings.Contains(l, "despacho"):
		return string(domain.TipoDespacho)
	case strings.Contains(l, "audiência") || strings.Contains(l, "audiencia"):
		return string(domain.TipoAudiencia)
	case strings.Contains(l, "intimação") || strings.Contains(l, "intimacao") || strings.Contains(l, "citação"):
		return string(domain.TipoIntimacao)
	default:
		return string(domain.TipoOutro)
	}
}

func montarTituloMNI(polos domain.Polos) string {
	ativoStr := "—"
	if len(polos.Ativo) > 0 {
		nomes := make([]string, 0, len(polos.Ativo))
		for _, p := range polos.Ativo {
			nomes = append(nomes, p.Nome)
		}
		ativoStr = strings.Join(nomes, ", ")
	}
	passivoStr := "—"
	if len(polos.Passivo) > 0 {
		nomes := make([]string, 0, len(polos.Passivo))
		for _, p := range polos.Passivo {
			nomes = append(nomes, p.Nome)
		}
		passivoStr = strings.Join(nomes, ", ")
	}
	return fmt.Sprintf("%s × %s", ativoStr, passivoStr)
}

func apenasDigitosStr(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
