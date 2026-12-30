import styles from "./page.module.css";

import { UploadFileLanding } from "./file-upload/UploadFileLanding";

export default function Home() {
  return (
    <div className={styles.page}>
      <main className={styles.main}>
        <UploadFileLanding />
      </main>
    </div>
  );
}
