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

package utils

import (
	"strings"
	"time"

	"github.com/jinzhu/gorm"

	"github.com/nethesis/windmill/ronzinante/models"
)

// timestamps are stored as time.Now().String():
// "2006-01-02 15:04:05.999999999 -0700 MST m=+0.000000001"
const timeLayout = "2006-01-02 15:04:05.999999999 -0700 MST"

// ParseTime parses a timestamp saved with time.Now().String()
func ParseTime(value string) (time.Time, error) {
	// strip the monotonic clock suffix if present
	if idx := strings.Index(value, " m="); idx != -1 {
		value = value[:idx]
	}
	return time.Parse(timeLayout, value)
}

// CloseSessionLogs sets the disconnection time on every operator connection
// of the given session which is still open: it happens when the operator
// terminal dies and nobody closes the log. Returns the number of closed logs.
func CloseSessionLogs(db *gorm.DB, sessionId string) int64 {
	res := db.Model(&models.Log{}).
		Where("session_id = ? AND (session_disconnected = '' OR session_disconnected IS NULL)", sessionId).
		Update("session_disconnected", time.Now().String())

	return res.RowsAffected
}

// ArchiveSession moves a session (an open tunnel) to the histories and closes
// all the operator connections still open on it.
// It is used when the tunnel is closed and when an orphan session is cleaned.
func ArchiveSession(db *gorm.DB, session *models.Session) {
	var history models.History

	// add to history this session if not already present
	db.Where("session_id = ?", session.SessionId).First(&history)
	if history.Id == 0 {
		history.SessionId = session.SessionId
		history.ServerId = session.ServerId
		// keep the time when the tunnel has been opened
		history.Started = session.Started
		db.Save(&history)
	}

	// the tunnel is gone: no operator can be still connected
	CloseSessionLogs(db, session.SessionId)

	db.Delete(session)
}
