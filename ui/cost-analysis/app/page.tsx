import styles from "./page.module.css";

import { UploadStatement } from "./file-upload/UploadStatement";

export default function Home() {
  return (
    <div className={styles.page}>
      <main className={styles.main}>
        <UploadStatement />
      </main>
    </div>
  );
}
