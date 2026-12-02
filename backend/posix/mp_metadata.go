// Copyright 2026 Versity Software
// This file is licensed under the Apache License, Version 2.0
// (the "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package posix

import (
	"errors"
	"os"
	"syscall"

	"github.com/versity/versitygw/backend"
	"github.com/versity/versitygw/backend/meta"
	"github.com/versity/versitygw/debuglogger"
	"github.com/versity/versitygw/s3err"
)

// partETagsMeta is the metadata storer of a Posix backend. The multipart
// metadata of an object holds the ETags of its parts, which only save
// GetPart from reading a part for its ETag, and make the metadata several
// times larger. Attributes can be limited in size, and on some filesystems
// all the attributes of a file share a small space. So the ETags give way:
// the metadata is stored without them when it doesn't fit with them, and
// they are dropped from an object when another of its attributes doesn't fit.
type partETagsMeta struct {
	meta.MetadataStorer
}

func (m partETagsMeta) StoreAttribute(f *os.File, bucket, object, attribute string, value []byte) error {
	err := m.MetadataStorer.StoreAttribute(f, bucket, object, attribute, value)
	if err == nil {
		return nil
	}

	if attribute == mpMetaKey {
		stripped, ok := withoutPartETags(value)
		if !ok {
			return err
		}
		debuglogger.Logf("storing multipart metadata of %v/%v without part etags (%v bytes with them): %v",
			bucket, object, len(value), err)
		return m.MetadataStorer.StoreAttribute(f, bucket, object, attribute, stripped)
	}

	if !errors.Is(err, s3err.GetAPIError(s3err.ErrNoSpaceLeftOnDevice)) && !errors.Is(err, syscall.ENOSPC) {
		return err
	}
	stored, getErr := m.MetadataStorer.RetrieveAttribute(f, bucket, object, mpMetaKey)
	if getErr != nil {
		return err
	}
	stripped, ok := withoutPartETags(stored)
	if !ok {
		return err
	}
	if m.MetadataStorer.StoreAttribute(f, bucket, object, mpMetaKey, stripped) != nil {
		return err
	}
	debuglogger.Logf("dropped part etags of %v/%v to make room for %v", bucket, object, attribute)

	return m.MetadataStorer.StoreAttribute(f, bucket, object, attribute, value)
}

// TestFile checks that a new file can hold the metadata, when the storer
// keeps it on the files themselves
func (m partETagsMeta) TestFile(f *os.File) error {
	if xt, ok := m.MetadataStorer.(meta.TmpFileTester); ok {
		return xt.TestFile(f)
	}
	return nil
}

// withoutPartETags returns stored multipart metadata without the ETags of
// the parts, and false when it has none to leave out
func withoutPartETags(value []byte) ([]byte, bool) {
	mpMeta, err := backend.UnmarshalMpUploadMetadata(value, false)
	if err != nil || len(mpMeta.ETags) == 0 {
		return nil, false
	}

	mpMeta.ETags = nil
	stripped, err := backend.MarshalMpUploadMetadata(mpMeta, false)
	if err != nil {
		return nil, false
	}
	return stripped, true
}
