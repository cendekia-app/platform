/** The document workspace: one editor with a live print preview for every document the school writes. */
export {
  approveDocument,
  createDocument,
  returnDocument,
  reviseDocument,
  saveVersion,
  studentIdOf,
  submitDocument,
  verifyCode,
} from "./actions";
export { DocumentLibrary, DocumentList, documentFlow, useDocuments } from "./flow";
export {
  changedKeys,
  createDocumentStore,
  DEFAULT_DOC_CONTEXT,
  DEFAULT_LAYOUT,
  DocumentDataContext,
  documents,
  formatNumber,
  nextSequence,
  STATUS_WORD,
  tanggal,
  unitCode,
  type DocCategory,
  type DocContextData,
  type DocLayout,
  type DocRecord,
  type DocRombel,
  type DocStaff,
  type DocStatus,
  type DocStudent,
  type DocSubject,
  type DocumentStore,
} from "./model";
export { TEMPLATES, templateOf, type DocTemplate } from "./templates";
export { DocumentWorkspace } from "./workspace";
