export const config = { api: { bodyParser: false } };

import formidable from 'formidable';
import fs from 'fs';

export default async function handler(req, res) {
  if (req.method !== 'POST') {
    return res.status(405).json({ ok: false, error: 'Method not allowed' });
  }

  try {
    const form = formidable({ 
      multiples: false,
      keepExtensions: true 
    });

    const { fields, files } = await new Promise((resolve, reject) => {
      form.parse(req, (err, flds, fls) => {
        if (err) reject(err);
        else resolve({ fields: flds, files: fls });
      });
    });

    const file = files.file;
    if (!file) {
      return res.status(400).json({ ok: false, error: 'Nenhum arquivo enviado' });
    }

    // TODO: Upload para S3/Cloudflare R2/OCI Object Storage
    // Por enquanto, move para /tmp (Vercel)
    const fileName = `lia-loca-${Date.now()}-${file.name}`;
    const newPath = `/tmp/${fileName}`;
    fs.renameSync(file.filepath, newPath);

    const fileUrl = `https://storage.example/lia-loca/${fileName}`; // substitua pela URL real

    console.log('Arquivo recebido:', fileUrl);

    return res.status(200).json({ 
      ok: true, 
      url: fileUrl,
      message: 'Arte do Photopea salva com sucesso'
    });
  } catch (e) {
    console.error('Erro no upload:', e);
    return res.status(500).json({ ok: false, error: e.message });
  }
}

