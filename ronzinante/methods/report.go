/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * This file is part of Windmill project.
 *
 * WindMill is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License,
 * or any later version.
 *
 * WindMill is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with WindMill.  If not, see COPYING.
 */

package methods

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/nethesis/windmill/ronzinante/database"
	"github.com/nethesis/windmill/ronzinante/utils"
)

// ReportRow is an operator connection to a unit, or a tunnel opened without
// any connection (no id, operator, start and end).
// The Session ID is a secret: it must never be part of the report.
type ReportRow struct {
	Id           *uint  `json:"id"`
	Operator     string `json:"operator"`
	Unit         string `json:"unit"`
	TunnelOpened string `json:"tunnel_opened"`
	Start        string `json:"start" gorm:"column:conn_start"`
	End          string `json:"end" gorm:"column:conn_end"`
}

// tunnel_opened of a connection is read from logs: old histories rows
// contain the close time of the tunnel
const reportConnections = `SELECT l.id, l.operator_id AS operator,
	COALESCE(h.server_id, s.server_id, '') AS unit, l.session_created AS tunnel_opened,
	l.session_connected AS conn_start, l.session_disconnected AS conn_end
	FROM logs l
	LEFT JOIN histories h ON h.session_id = l.session_id
	LEFT JOIN sessions s ON s.session_id = l.session_id
	WHERE 1=1`

const reportTunnels = `SELECT NULL, '', t.server_id, t.started, '', ''
	FROM (SELECT session_id, server_id, started FROM histories
	      UNION ALL SELECT session_id, server_id, started FROM sessions) t
	WHERE NOT EXISTS (SELECT 1 FROM logs l WHERE l.session_id = t.session_id)`

// formatTime converts a time.Now().String() timestamp to RFC 3339
func formatTime(value string) string {
	t, err := utils.ParseTime(value)
	if err != nil {
		return value
	}
	return t.Format(time.RFC3339)
}

// csvCell avoids formula execution when the report is opened with a
// spreadsheet: unit names are chosen by the client
func csvCell(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}
	return value
}

func GetReport(c *gin.Context) {
	operator := c.Query("operator")
	session := c.Query("session")
	from := c.Query("from")
	to := c.Query("to")
	units := []string{}
	for _, value := range c.QueryArray("unit") {
		for _, unit := range strings.Split(value, ",") {
			if unit = strings.TrimSpace(unit); unit != "" {
				units = append(units, unit)
			}
		}
	}

	for _, day := range []string{from, to} {
		if _, err := time.Parse("2006-01-02", day); day != "" && err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid date: use YYYY-MM-DD"})
			return
		}
	}

	// each filter has a condition on connections and one on tunnels
	connSQL, connArgs := reportConnections, []interface{}{}
	tunnelSQL, tunnelArgs := reportTunnels, []interface{}{}
	filter := func(connCond string, tunnelCond string, value interface{}) {
		connSQL += " AND " + connCond
		connArgs = append(connArgs, value)
		tunnelSQL += " AND " + tunnelCond
		tunnelArgs = append(tunnelArgs, value)
	}
	if len(units) > 0 {
		filter("COALESCE(h.server_id, s.server_id) IN (?)", "t.server_id IN (?)", units)
	}
	if session != "" {
		filter("l.session_id = ?", "t.session_id = ?", session)
	}
	if from != "" {
		filter("LEFT(l.session_connected, 10) >= ?", "LEFT(t.started, 10) >= ?", from)
	}
	if to != "" {
		filter("LEFT(l.session_connected, 10) <= ?", "LEFT(t.started, 10) <= ?", to)
	}

	// tunnels without connections can't match an operator
	query, args := connSQL, connArgs
	if operator != "" {
		query += " AND l.operator_id = ?"
		args = append(args, operator)
	} else {
		query += " UNION ALL " + tunnelSQL
		args = append(args, tunnelArgs...)
	}

	rows := []ReportRow{}
	err := database.Instance().
		Raw("SELECT * FROM ("+query+") r ORDER BY COALESCE(NULLIF(conn_start, ''), tunnel_opened)", args...).
		Scan(&rows).Error
	if err != nil {
		fmt.Printf("[report] query failed: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Report query failed"})
		return
	}

	for i := range rows {
		rows[i].TunnelOpened = formatTime(rows[i].TunnelOpened)
		rows[i].Start = formatTime(rows[i].Start)
		rows[i].End = formatTime(rows[i].End)
	}

	if c.Query("format") != "csv" {
		c.JSON(http.StatusOK, rows)
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{"id", "operator", "unit", "tunnel_opened", "start", "end"})
	for _, row := range rows {
		id := ""
		if row.Id != nil {
			id = strconv.FormatUint(uint64(*row.Id), 10)
		}
		writer.Write([]string{id, csvCell(row.Operator), csvCell(row.Unit), row.TunnelOpened, row.Start, row.End})
	}
	writer.Flush()
}
