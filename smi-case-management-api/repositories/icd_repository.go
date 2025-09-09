package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/models/entities"
)

type IcdRepository interface {
	ReadPreDiagnose(ctx context.Context, db *sql.DB, diagnoseCode string, diagnoseDesc string) (*[]entities.Icd, error)
}

type IcdRepositoryImpl struct {
}

func NewIcdRepository() IcdRepository {
	return &IcdRepositoryImpl{}
}


func (repository *IcdRepositoryImpl) ReadPreDiagnose(ctx context.Context, db *sql.DB, diagnoseCode string, diagnoseDesc string) (*[]entities.Icd, error) {
    log.Println("Icd repository, ReadPreDiagnose method")

    query := `
        SELECT 
            id,
            icd_chapter AS chapterDiagnose,
	        icd_block AS diagnoseBlock,
            icd_code AS codeDiagnose,
            icd_description AS diagnoseDesc,
            create_date AS createdDate
        FROM icd 
        WHERE 
            (NULLIF(?, '') IS NULL OR icd_code LIKE '%' + ? + '%') 
            AND (NULLIF(?, '') IS NULL OR icd_description LIKE '%' + ? + '%');
    `

    log.Printf("Query: %s\n", query)
    log.Printf("Params: diagnoseCode=%s, diagnoseDesc=%s\n", diagnoseCode, diagnoseDesc)

    rows, err := db.QueryContext(ctx, query, diagnoseCode, diagnoseCode, diagnoseDesc, diagnoseDesc)
    if err != nil {
        log.Println("Error executing query:", err)
        return nil, err
    }
    defer rows.Close()

    var result []entities.Icd

    for rows.Next() {
        var preDiagnose entities.Icd

        err := rows.Scan(
            &preDiagnose.Id,
            &preDiagnose.ChapterDiagnose,
            &preDiagnose.DiagnoseBlock,
            &preDiagnose.DiagnoseCode,
            &preDiagnose.DiagnoseDesc,
            &preDiagnose.CreatedDate,
            
        )

        if err != nil {
            log.Println("Error scanning row:", err)
            return nil, err
        }

        result = append(result, preDiagnose)
    }

    if err := rows.Err(); err != nil {
        log.Println("Error during rows iteration:", err)
        return nil, err
    }

    if len(result) == 0 {
        return &[]entities.Icd{}, nil
    }

    return &result, nil
}



