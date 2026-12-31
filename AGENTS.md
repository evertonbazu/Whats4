# Versionamento e histórico de alterações

A cada alteração no Whats4, avance a versão em `VERSION` e atualize `CHANGELOG.md` no mesmo commit com a nova versão, a data em `AAAA-MM-DD` e o resumo do que foi feito.

- **MAJOR** para mudanças incompatíveis. Incremente o primeiro número e zere os demais.
- **MINOR** para funcionalidades novas compatíveis. Incremente o segundo número e zere o patch.
- **PATCH** para correções, documentação e manutenção compatíveis. Incremente o terceiro número.

Quando uma alteração reúne tipos diferentes, aplique o incremento mais alto. Use `VERSION` como fonte da versão da compilação e do instalador. Crie a tag `vMAJOR.MINOR.PATCH` no commit versionado. A publicação de pacotes como lançamento no GitHub usa o fluxo de release.
