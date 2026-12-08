export type TipoExplicacaoAto =
    | 'conclusao_despacho'
    | 'despacho_proferido'
    | 'expedicao_documento'
    | 'decurso_prazo';

export interface ExplicacaoAto {
    tipo: TipoExplicacaoAto;
    rotulo: string;
    resumo: string;
    orientacao: string;
}

export const EXPLICACOES_MOVIMENTACAO: Record<TipoExplicacaoAto, ExplicacaoAto> = {
    conclusao_despacho: {
        tipo: 'conclusao_despacho',
        rotulo: 'Encaminhamento para análise · Conclusão para despacho',
        resumo: 'O processo foi encaminhado ao gabinete do juiz para análise. Ainda não há despacho ou decisão proferida neste ato.',
        orientacao: 'Aguarde a devolução dos autos pelo gabinete com o despacho ou decisão publicada.',
    },
    despacho_proferido: {
        tipo: 'despacho_proferido',
        rotulo: 'Ato judicial emitido · Despacho proferido',
        resumo: 'O juiz já analisou os autos e proferiu um despacho determinando uma providência ou impulso processual.',
        orientacao: 'Confira o teor do despacho e verifique se há intimação ou abertura de prazo para manifestação.',
    },
    expedicao_documento: {
        tipo: 'expedicao_documento',
        rotulo: 'Ato cartorário · Expedição de documento',
        resumo: 'A secretaria ou cartório emitiu um documento oficial (como mandado, ofício, alvará, carta ou intimação) para cumprimento ou ciência.',
        orientacao: 'Acompanhe a juntada do comprovante de cumprimento, entrega ou leitura da intimação.',
    },
    decurso_prazo: {
        tipo: 'decurso_prazo',
        rotulo: 'Contagem encerrada · Decurso de prazo',
        resumo: 'O prazo fixado anteriormente se encerrou na data certificada nos autos, com ou sem manifestação da parte intimada.',
        orientacao: 'Verifique se a petição foi protocolada dentro do prazo ou se houve preclusão registrada pelo cartório.',
    },
};

export function normalizarTextoComparacao(valor?: string | null): string {
    if (!valor) return '';
    return valor
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .replace(/\s+/g, ' ')
        .trim()
        .toLowerCase();
}

export function identificarExplicacaoAto(
    titulo?: string | null,
    complemento?: string | null,
): ExplicacaoAto | null {
    const base = normalizarTextoComparacao(titulo);
    const comp = normalizarTextoComparacao(complemento);
    const combinado = `${base} ${comp}`.trim();
    if (!combinado) return null;

    // 1. Decurso de prazo
    if (/(decurso de prazo|decorrido o prazo|certidao de decurso|transcorrido o prazo|prazo decorrido)/.test(combinado)) {
        return EXPLICACOES_MOVIMENTACAO.decurso_prazo;
    }

    // 2. Conclusão para despacho/decisão/sentença (encaminhamento ao juiz, ainda sem despacho proferido)
    if (/(concluso|conclusos|conclusao)\s+(para|ao|a)?\s*(despacho|decisao|sentenca|juiz|julgamento|gabinete)/.test(combinado) || /^conclusao\b/.test(base)) {
        return EXPLICACOES_MOVIMENTACAO.conclusao_despacho;
    }

    // 3. Despacho proferido (ato já emitido pelo juiz — nunca confundir com conclusão)
    if (
        /(proferido despacho|despacho proferido|despacho de mero expediente|mero expediente|proferido o despacho)/.test(combinado) ||
        (/\bdespacho\b/.test(base) && !/conclus/.test(combinado))
    ) {
        return EXPLICACOES_MOVIMENTACAO.despacho_proferido;
    }

    // 4. Expedição de documento
    if (
        /(expedicao de|expedida? |mandado expedido|oficio expedido|alvara expedido|carta.*expedida|intimacao expedida)/.test(
            combinado,
        )
    ) {
        return EXPLICACOES_MOVIMENTACAO.expedicao_documento;
    }

    return null;
}

export function deveExibirComplemento(titulo?: string | null, complemento?: string | null): boolean {
    const normComp = normalizarTextoComparacao(complemento);
    if (!normComp) return false;
    const normTitulo = normalizarTextoComparacao(titulo);
    return normComp !== normTitulo;
}
