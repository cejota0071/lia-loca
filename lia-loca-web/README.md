# LiaLoca – Festas do Sonho em Uberlândia

A LiaLoca nasceu pra transformar qualquer canto em celebração. Somos mais do que locação de painéis, cadeiras e mesas — somos o **modo festa ativado**. Aqui você monta, aluga e, se quiser, a gente entrega tudo montadinho, com toppers personalizados e indicações de parceiros (buffet, doces, foto e equipe de apoio). Festa pequena, média ou épica, a LiaLoca dá conta. **Seu momento, nossa bagunça organizada.**

## ✨ O que tem aqui
- Landing **rápida** com vídeo de fundo (chá revelação), CTA e formulário de lead (HubSpot-ready).
- **Configuração de aluguel** com frete dinâmico, caução e Whats.
- Integração **Designer I.A.** via Photopea (personalização de toppers/arts).
- Endpoints serverless:
  - `POST /api/lead` – captar leads e enviar ao CRM
  - `POST /api/checkout` – iniciar pagamento (Pix/cartão)
  - `POST /api/upload` – receber arte gerada (Photopea)
  - `POST /api/sign` – gerar/assinar contrato (stub)

## 🚀 Deploy
- Vercel: conecte o repo e publique.  
- `vercel.json` já cuida de cache de vídeo/imagem e reescrita para `/src/index.html`.

## 🔧 Ambiente
Copie `.env.example` para `.env` e preencha credenciais:

```
LEAD_WEBHOOK=...
DUMMY_CHECKOUT_URL=...
```

## 🧪 Testes locais
```
npm i -g vercel
vercel dev
```

## 🛣️ Roadmap
- [ ] Conectar HubSpot Forms Oficial
- [ ] Provedor de pagamento real (Pix/Cartão)
- [ ] Assinatura digital do contrato
- [ ] Estoque com bloqueio por data
- [ ] Galeria de temas expandidas
- [ ] CSV de produção em lote (toppers)

## 📜 Licença
MIT — uso livre, sem mimimi.

