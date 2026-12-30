import styles from "./../page.module.css";
import { UploadFileButton } from "./UploadFileButton";

export function UploadFileLanding() {
    return (
        <div id="uploadFileLandingParent" style={{
            width: "100%",
            display: "flex",
            flexDirection: "column",
            alignItems: "center"
        }}>
            <div className={styles.intro} style={{
                display: "flex",
                textAlign: "center",
                alignItems: "center"
            }}>
                <h1>
                    Upload a Chase credit card statement
                </h1>
                <p>
                    On upload, a table will display with the contents for categorization / analysis.
                </p>
            </div>
            <div id="uploadButtonPanel" className={styles.ctas} style={{
                padding: "2rem",
                display: "flex",
                justifyContent: "center",
            }}>
                <UploadFileButton/>
            </div>
        </div>
    )
}