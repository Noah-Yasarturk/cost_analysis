"use client";

import { useState } from "react";
import styles from "./../page.module.css";
import { UploadFileButton } from "./UploadFileButton";

export function UploadStatement() {
    const [file, setFile] = useState<File>();

    const uploadPdfToServer = async (selectedPdf: File) => {
        setFile(selectedPdf)
        console.log(`Got file from selection: ${selectedPdf.name} ${selectedPdf.type}`)

        const formData = new FormData();
        formData.append('statement', selectedPdf)
        try {
            const result = await fetch('http://localhost:8080/cc-statement', // TODO: env config
                {
                    method: 'POST',
                    body: formData
                }
            );
            const data = await result.json();
            // TODO process data into table view
            console.log(data);
        } catch (error) {
            // TODO error page
            console.log(error);
        }

    }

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
                    Upload a credit card statement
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
                <UploadFileButton pdfFileDataHandler={uploadPdfToServer}/>
            </div>
        </div>
    )
}