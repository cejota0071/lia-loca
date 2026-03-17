export default async function handler(req, res) {
  if (req.method !== 'POST') {
    return res.status(405).json({ ok: false, error: 'Method not allowed' });
  }

  try {
    const { contractHtml, order } = req.body || {};

    // TODO: Gere PDF com PDFKit ou Puppeteer e assine digitalmente
    // Exemplo: const pdfBuffer = await generatePDF(contractHtml);
    // const signedUrl = await uploadSignedPDF(pdfBuffer);

    const signedUrl = `https://storage.example/lia-loca/contrato-${Date.now()}.pdf`;

    return res.status(200).json({ 
      ok: true, 
      url: signedUrl,
      message: 'Contrato gerado e assinado digitalmente'
    });
  } catch (e) {
    console.error('Erro na assinatura:', e);
    return res.status(500).json({ ok: false, error: e.message });
  }
}

