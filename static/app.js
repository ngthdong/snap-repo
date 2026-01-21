async function downloadRepo() {
    const urlInput = document.getElementById('urlInput');
    const btn = document.getElementById('btnDownload');
    const msg = document.getElementById('msg');
    const url = urlInput.value.trim();

    if (!url) {
        showMsg("Please enter a GitHub URL.", "error");
        return;
    }

    // Reset UI
    btn.disabled = true;
    btn.innerText = "Processing...";
    msg.innerText = "";
    msg.className = "message";

    try {
        const response = await fetch('/download', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ url })
        });

        if (!response.ok) {
            const text = await response.text();
            throw new Error(text);
        }

        // Handle file download
        const blob = await response.blob();
        const downloadUrl = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = downloadUrl;

        const contentDisposition = response.headers.get('Content-Disposition');
        let fileName = 'repo.zip';
        if (contentDisposition) {
            const match = contentDisposition.match(/filename="(.+)"/);
            if (match) fileName = match[1];
        }

        a.download = fileName;
        document.body.appendChild(a);
        a.click();
        a.remove();
        window.URL.revokeObjectURL(downloadUrl);

        showMsg("Download completed successfully!", "success");
        urlInput.value = "";
    } catch (err) {
        showMsg("Error: " + err.message, "error");
    } finally {
        btn.disabled = false;
        btn.innerText = "Download";
    }
}

function showMsg(text, type) {
    const msg = document.getElementById('msg');
    msg.innerText = text;
    msg.className = "message " + type;
}
