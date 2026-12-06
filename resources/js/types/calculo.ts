export interface IndiceInfo {
    codigo: string;
    nome: string;
    categoria?: string;
    fonte: string;
    periodicidade: string;
    data_inicio_disponivel: string;
    data_fim_disponivel: string;
    descricao: string;
}

export type TipoParcela =
    | 'DEBITO'
    | 'CUSTA_PROCESSUAL'
    | 'DESPESA_PROCESSUAL'
    | 'PAGAMENTO_PARCIAL';

export interface ParcelaFormItem {
    numero_item: number;
    descricao: string;
    tipo: TipoParcela;
    data_vencimento: string;
    valor_original: string;
}

export interface ItemLiquidado {
    numero_item: number;
    descricao: string;
    tipo: TipoParcela;
    data_vencimento: string;
    data_inicio_juros: string;
    valor_original: string;
    fator_correcao: string;
    valor_corrigido: string;
    taxa_juros_acumulada_percentual: string;
    valor_juros_mora: string;
    valor_juros_compensatorios: string;
    valor_multa_moratoria: string;
    total_item: string;
    observacoes?: string;
}

export interface ResumoCalculo {
    data_atualizacao: string;
    indexador: string;
    indexador_nome: string;
    total_principal_original: string;
    total_principal_corrigido: string;
    total_correcao_monetaria: string;
    total_juros_mora: string;
    total_juros_compensatorios: string;
    total_juros: string;
    total_multa_moratoria: string;
    total_custas_e_despesas: string;
    total_abatimentos: string;
    imputado_juros_art354: string;
    imputado_principal_art354: string;
    subtotal_condenacao: string;
    multa_art_523_cpc: string;
    honorarios_art_523_cpc: string;
    honorarios_sucumbenciais: string;
    total_multas: string;
    total_honorarios: string;
    total_geral_devido: string;
    total_geral: string;
}

export interface CalculoJudicialResponse {
    ok: boolean;
    sucesso: boolean;
    mensagem?: string;
    resumo: ResumoCalculo;
    itens_liquidados: ItemLiquidado[];
    itens: ItemLiquidado[];
    notas_metodologicas: string[];
    notas_legais: string[];
}

export interface CalculoSalvoRecord {
    id: number;
    uuid: string;
    hash_validacao: string;
    processo_juridico_id?: number | null;
    processo_cnj?: string;
    processo_titulo?: string;
    processo_tribunal?: string;
    numero_processo: string | null;
    data_inicio?: string;
    data_atualizacao: string;
    indexador_codigo: string;
    valor_original?: number;
    principal_corrigido?: number;
    juros?: number;
    multa?: number;
    honorarios?: number;
    total_geral: string | number;
    criado_em_formatado?: string;
    lead_nome: string | null;
    lead_email: string | null;
    lead_whatsapp: string | null;
    lead_oab: string | null;
    status_lead: string;
    created_at: string;
}
