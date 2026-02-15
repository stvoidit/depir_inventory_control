package server

import (
	"context"
	"html/template"
	"io"
)

var tmpl *template.Template

func init() {
	tmpl, _ = template.New("request_template").Parse(requestTemplate)
}

func (app *Application) WriteRequestTemplate(ctx context.Context, w io.Writer, requestID uint64) error {
	rdp, err := app.db.SelectDataPDF(ctx, requestID)
	if err != nil {
		return err
	}
	return tmpl.Execute(w, rdp)
}

const requestTemplate = `
<!DOCTYPE html>
<html lang="ru">

<head>
    <meta charset="UTF-8">
    <style>
        body,
        html {
            margin: 0;
            padding: 0;
        }

        * {
            box-sizing: border-box !important;
            font-family: 'Times New Roman', Calibri, Times, serif;
        }

        .c-page {
            min-height: 100vh !important;
            width: 100vw !important;
        }

        .c-grid {
            display: flex !important;
            flex-wrap: wrap !important;
        }

        .text-center {
            text-align: center !important;
        }

        .header {
            width: 100vw !important;
            font-size: 1.5em;
            margin-top: 2em;
        }

        .footer {
            width: 80vw !important;
            display: grid;
        }

        .space-between {
            display: flex;
            justify-content: space-between !important;
        }

        .mtop {
            padding-top: 2em;
        }

        .bottom {
            padding-bottom: 2em;
        }

        .empty-block {
            padding-top: 1em;
            padding-bottom: 1em;
        }

        .container {
            display: flex;
            justify-content: center;
            width: 100vw;
        }

        .order-table>thead>tr>th,
        .order-table>tbody>tr>td {
            border: 1px solid black;
        }

        .requisits-table>tbody>tr>td:first-child {
            font-weight: bold;
            font-size: 1.25em;
            vertical-align: text-top;
        }

        @-moz-document url-prefix() {
            .ff-margin {
                margin-top: 6em;
            }
        }

        .sign-item {
            width: 100%;
        }

        .divider {
            width: 40%;
        }

        th,
        td {
            padding: 0.25em;
        }

        table {
            width: 80vw;
            border-spacing: 0;
            border-collapse: collapse;
        }

        .bottom-line {
            margin-top: 1em;
            border-bottom: 1px solid black;
        }

        .top-line {
            margin-top: 1.75em;
            border-top: 1px solid black;
            font-size: 0.75em;
        }

        .sign-container {
            display: grid;
            grid-template-columns: auto 1fr auto;
        }
    </style>
</head>


<body>

    <div class="c-page">
        <div class="c-grid">
            <div class="header bottom">
                <div></div>
                <div class="text-center d-vertical-align">
                    <span><b>Заявка №{{.ID}} от {{.Created}}</b></span>
                </div>
            </div>
            <br>
            <div class="container bottom">
                <table class="requisits-table">
                    <tbody>
                        <tr>
                            <td width="50%">ФИО заказчика:</td>
                            <td>{{.CustomerFullname}}</td>
                        </tr>
                        <tr>
                            <td>Вн. Телефон:</td>
                            <td>{{.TLF}}</td>
                        </tr>
                        <tr>
                            <td>Кабинет:</td>
                            <td>{{.OfficeNumber}}</td>
                        </tr>
                        <tr>
                            <td>Управление/отдел</td>
                            <td>{{.Department}}</td>
                        </tr>
                        <tr>
                            <td>Комментарий заказчика</td>
                            <td>{{.CustomerComment}}</td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <div class="container bottom">
                <table class="order-table">
                    <thead>
                        <tr>
                            <th width="5%">№</th>
                            <th>Наименование позиции</th>
                            <th width="20%">Количество</th>
                            <th width="15%">Ед. измерения</th>
                        </tr>
                    </thead>
                    <tbody>
                        {{ range .Items }}
                        <tr>
                            <td>{{ .N }}</td>
                            <td>{{ .Label }}</td>
                            <td>{{ .QuantityIssued }}</td>
                            <td>{{ .Unit }}</td>
                        </tr>
                        {{end}}
                    </tbody>
                </table>
            </div>
            <div class="empty-block bottom"></div>
            <div class="container">
                <div class="footer space-between bottom">
                    <div class="sign-item">
                        <div>Выдал:</div>
                        <div class="bottom-line">
                            {{.Executor}}
                        </div>
                        <div class="text-center top-line">
                            (Подпись получателя)
                        </div>
                        <div class="sign-container">
                            <div>
                                «___»
                            </div>
                            <div class="bottom-line"></div>
                            <div> 20___г.</div>
                        </div>
                    </div>
                    <div class="divider"></div>
                    <div class="sign-item">
                        <div>Получил:</div>
                        <div class="bottom-line">
                            {{.Customer}}
                        </div>
                        <div class="text-center top-line">
                            (Подпись получателя)
                        </div>
                        <div class="sign-container">
                            <div>
                                «___»
                            </div>
                            <div class="bottom-line"></div>
                            <div> 20___г.</div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

</body>
<script>

</script>

</html>`
