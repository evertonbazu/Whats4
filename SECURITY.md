# Política de segurança

<a name="-reporting-security-vulnerabilities"></a>

## Como relatar uma vulnerabilidade

Se você descobrir uma vulnerabilidade no **Whats4Linux**, faça o relato por um canal privado.

<a name="how-to-report"></a>

### Canais de relato

Abra um **aviso de segurança privado no GitHub** ou fale diretamente com o mantenedor, caso o repositório informe um contato. Mantenha o relato fora das issues públicas.

Inclua no relato:

- Uma descrição clara do problema.
- As etapas para reproduzi-lo, quando aplicável.
- O impacto potencial.
- Logs, rastreamentos de pilha ou detalhes da prova de conceito que ajudem a entender o problema.

Confirmaremos o recebimento assim que possível e trabalharemos na correção.

<a name="-response-expectations"></a>

## Prazos e resposta

Confirmamos o recebimento em prazo razoável, avaliamos a gravidade e o impacto e coordenamos a correção ou a mitigação. Pedimos que você dê tempo para investigar o relato e aguarde a disponibilidade de uma correção antes da divulgação pública.

<a name="-security-scope"></a>

## Escopo da política

<a name="in-scope"></a>

### Dentro do escopo

- Integração com o protocolo do WhatsApp pela biblioteca `whatsmeow`.
- Sincronização e armazenamento de mensagens.
- Processamento e cache de mídias.
- Comunicação entre processos da interface e do backend.
- Gerenciamento do estado de autenticação.
- Armazenamento e permissões de dados locais.

<a name="out-of-scope"></a>

### Fora do escopo

- Vulnerabilidades na infraestrutura do WhatsApp ou da Meta.
- Bloqueios ou restrições de contas impostos pelo WhatsApp.
- Problemas causados por servidores do WhatsApp modificados ou não oficiais.
- Problemas introduzidos por forks ou compilações distribuídas por terceiros.

<a name="-data--privacy-considerations"></a>

## Dados e privacidade

O Whats4Linux guarda os dados do usuário **no computador** e não coleta dados de uso ou telemetria. A criptografia e o processamento do protocolo dependem da biblioteca `whatsmeow`.

Quem contribui com o projeto deve:

- Evitar registrar ou expor informações sensíveis, incluindo conteúdo de mensagens, chaves ou identificadores.
- Preservar as proteções criptográficas e do protocolo.
- Seguir o princípio do menor privilégio.

<a name="-known-limitations"></a>

## Limitações conhecidas

O Whats4Linux é um cliente **não oficial**. O uso de um cliente não oficial pode violar os Termos de Serviço do WhatsApp. Restrições e bloqueios de conta estão fora do controle do projeto. Use o software a seu critério.

<a name="-responsible-disclosure"></a>

## Divulgação responsável

O projeto incentiva a divulgação responsável. Quando cabível, pesquisadores que seguirem esta política receberão crédito com o seu consentimento.
