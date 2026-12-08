import { normalizarTextoComparacao } from './processoExplicacoes';

export interface PrazoDetectadoFonte {
    tipo: 'prazo_processual' | 'previsao_tribunal';
    dias?: number;
    dataISO?: string;
    rotulo: string;
}

export interface SituacaoProcessoAnalise {
    resumoCurto: string;
    sugestaoSistema: string;
    prazoDetectado: PrazoDetectadoFonte | null;
}

function toISODate(dataFormatada?: string): string | undefined {
    if (!dataFormatada) return undefined;
    const br = dataFormatada.trim().match(/^(\d{2})\/(\d{2})\/(\d{4})/);
    if (br) return `${br[3]}-${br[2]}-${br[1]}`;
    const iso = dataFormatada.trim().match(/^(\d{4})-(\d{2})-(\d{2})/);
    if (iso) return `${iso[1]}-${iso[2]}-${iso[3]}`;
    return undefined;
}

export function analisarSituacaoAto(
    descricao?: string | null,
    complemento?: string | null,
    dataFormatada?: string | null,
): SituacaoProcessoAnalise {
    const desc = (descricao || '').trim();
    const comp = (complemento || '').trim();
    const norm = normalizarTextoComparacao(`${desc} ${comp}`);
    const dataISO = toISODate(dataFormatada || undefined);

    // 1. Extrai prazo processual explícito informado pela fonte (ex: "prazo de 15 dias", "em 5 dias")
    const matchPrazo = norm.match(/\b(?:prazo(?:\s+comum)?\s+de|no\s+prazo\s+de|em)\s+(\d{1,3})\s+dias?\b/);
    if (matchPrazo && !/conclus/.test(norm)) {
        const dias = Number(matchPrazo[1]);
        if (dias > 0 && dias <= 180) {
            return {
                resumoCurto: `${desc || 'Ato processual'} com prazo informado de ${dias} dia(s).`,
                sugestaoSistema:
                    'Sugestão do sistema: confira a forma de intimação e calcule o vencimento fatal antes de agendar.',
                prazoDetectado: {
                    tipo: 'prazo_processual',
                    dias,
                    dataISO,
                    rotulo: `Prazo processual informado: ${dias} dia(s)`,
                },
            };
        }
    }

    // 2. Conclusão ao gabinete: previsão do tribunal (NÃO é prazo processual da parte)
    if (/(concluso|conclusos|conclusao)\s+(para|ao|a)?\s*(despacho|decisao|sentenca|juiz|gabinete)/.test(norm)) {
        return {
            resumoCurto: 'Autos encaminhados ao gabinete para análise judicial (aguardando manifestação do tribunal).',
            sugestaoSistema:
                'Sugestão do sistema: acompanhar retorno dos autos. Não há prazo processual aberto para a parte.',
            prazoDetectado: {
                tipo: 'previsao_tribunal',
                dataISO,
                rotulo: 'Previsão / aguardo de decisão do tribunal (sem prazo processual)',
            },
        };
    }

    // 3. Intimação / citação sem número explícito de dias
    if (/(intimacao|intimado|citacao|citado)/.test(norm)) {
        return {
            resumoCurto: `${desc || 'Intimação registrada'} — verificar abertura de prazo legal.`,
            sugestaoSistema:
                'Sugestão do sistema: abra o teor da intimação/publicação e utilize o calculador de prazos se aplicável.',
            prazoDetectado: {
                tipo: 'prazo_processual',
                dias: 15,
                dataISO,
                rotulo: 'Possível prazo processual (verifique os dias no ato)',
            },
        };
    }

    // 4. Despacho / Decisão / Sentença proferido
    if (/(despacho|decisao|sentenca|julgamento)/.test(norm)) {
        return {
            resumoCurto: `${desc || 'Ato judicial proferido'} registrado no histórico.`,
            sugestaoSistema:
                'Sugestão do sistema: ler o teor do pronunciamento e verificar eventual intimação ou recurso cabível.',
            prazoDetectado: null,
        };
    }

    // 5. Decurso de prazo
    if (/(decurso de prazo|decorrido o prazo|certidao de decurso)/.test(norm)) {
        return {
            resumoCurto: 'Prazo certificado como decorrido nos autos.',
            sugestaoSistema:
                'Sugestão do sistema: confirmar se houve protocolo tempestivo ou providenciar manifestação.',
            prazoDetectado: null,
        };
    }

    return {
        resumoCurto: desc ? `Último ato registrado: ${desc}.` : 'Sem movimentações recentes registradas.',
        sugestaoSistema: 'Sugestão do sistema: acompanhe os próximos movimentos por e-mail.',
        prazoDetectado: null,
    };
}
