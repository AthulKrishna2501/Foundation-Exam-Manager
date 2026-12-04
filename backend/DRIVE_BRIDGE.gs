/**
 * Google Apps Script Drive Bridge for Student Coordinator Management Platform
 *
 * Deploy as a Web App (Execute as: Me, Who has access: Anyone) and paste the
 * /exec URL into backend/.env as APPS_SCRIPT_WEBHOOK_URL.
 */

const BRIDGE_CONFIG = {
  TEMPLATE_SPREADSHEET_ID: '1x5xK5TT2XRGKEAJD7boQbkroIbFu3HOzHzU6gC_Ax6o',
  PARENT_FOLDER_ID: '1vA4XywvD-sbRsnIjEoFJHn3cZ3mOAgFl',
  WEBHOOK_SECRET: 'FEM-BRIDGE-2026'
};

function doPost(e) {
  const lock = LockService.getScriptLock();
  lock.waitLock(30000);

  try {
    const data = JSON.parse(e.postData.contents || '{}');
    if (data.secret !== BRIDGE_CONFIG.WEBHOOK_SECRET) {
      return jsonResponse_({ ok: false, error: 'Unauthorized webhook secret.' });
    }

    const batchName = String(data.batch_name || '').trim().toUpperCase();
    const sheetName = String(data.sheet_name || '').trim();
    const existingUrl = String(data.spreadsheet_url || '').trim();
    const coordinators = Array.isArray(data.coordinators) ? data.coordinators : [];

    if (!batchName || !sheetName) {
      return jsonResponse_({ ok: false, error: 'batch_name and sheet_name are required.' });
    }

    let spreadsheetUrl = existingUrl;
    let spreadsheet = null;

    if (!spreadsheetUrl) {
      const rootFolder = DriveApp.getFolderById(BRIDGE_CONFIG.PARENT_FOLDER_ID);
      const batchFolder = findOrCreateBatchFolder_(rootFolder, batchName);

      // Reuse existing sheet if already created with exact name, otherwise clone template
      const existingFiles = batchFolder.getFilesByName(sheetName);
      if (existingFiles.hasNext()) {
        const existingFile = existingFiles.next();
        spreadsheetUrl = existingFile.getUrl();
        spreadsheet = SpreadsheetApp.openById(existingFile.getId());
      } else {
        const template = DriveApp.getFileById(BRIDGE_CONFIG.TEMPLATE_SPREADSHEET_ID);
        const copied = template.makeCopy(sheetName, batchFolder);
        spreadsheetUrl = copied.getUrl();
        spreadsheet = SpreadsheetApp.openById(copied.getId());
      }
    } else {
      const match = spreadsheetUrl.match(/\/d\/([a-zA-Z0-9-_]+)/);
      if (match) {
        spreadsheet = SpreadsheetApp.openById(match[1]);
      }
    }

    if (spreadsheet && coordinators.length > 0) {
      coordinators.forEach(function (c) {
        const email = String(c.email || '').trim().toLowerCase();
        const name = String(c.name || 'Coordinator').trim();
        if (!email) return;

        try {
          spreadsheet.addEditor(email);
          MailApp.sendEmail({
            to: email,
            subject: 'Spreadsheet Shared: ' + sheetName,
            body:
              'Hi ' + name + ',\n\n' +
              'You have been allocated to "' + sheetName + '".\n\n' +
              'Open the exam spreadsheet here:\n' + spreadsheetUrl + '\n\n' +
              'Please add your Name, Batch, and Google Meet link in the "SC-Meeting Links" tab.\n'
          });
        } catch (err) {
          // Continue sharing with remaining coordinators
        }
      });
    }

    return jsonResponse_({ ok: true, spreadsheet_url: spreadsheetUrl });
  } catch (err) {
    return jsonResponse_({ ok: false, error: err.message });
  } finally {
    lock.releaseLock();
  }
}

function findOrCreateBatchFolder_(rootFolder, batchName) {
  const normalizedTarget = batchName.replace(/\s+/g, '').toUpperCase();
  const subfolders = rootFolder.getFolders();
  while (subfolders.hasNext()) {
    const f = subfolders.next();
    if (f.getName().replace(/\s+/g, '').toUpperCase() === normalizedTarget) {
      return f;
    }
  }
  return rootFolder.createFolder(batchName);
}

function jsonResponse_(obj) {
  return ContentService.createTextOutput(JSON.stringify(obj))
    .setMimeType(ContentService.MimeType.JSON);
}
