package cmd

import (
	"fmt"

	"github.com/aptly-dev/aptly/deb"
	"github.com/smira/commander"

	"github.com/aptly-dev/aptly/database/goleveldb"
)

// aptly db recover
func aptlyDBRecover(cmd *commander.Command, args []string) error {
	var err error

	if len(args) != 0 {
		cmd.Usage()
		return commander.ErrCommandError
	}

	context.Progress().Printf("Recovering database...\n")
	if err = goleveldb.RecoverDB(context.DBPath()); err != nil {
		return err
	}

	context.Progress().Printf("Checking database integrity...\n")
	err = checkIntegrity()

	return err
}

func makeCmdDBRecover() *commander.Command {
	cmd := &commander.Command{
		Run:       aptlyDBRecover,
		UsageLine: "recover",
		Short:     "recover DB after crash",
		Long: `
Database recover does its' best to recover the database after a crash.
It is recommended to backup the DB before running recover.

Example:

  $ aptly db recover
`,
	}

	return cmd
}

func checkIntegrity() error {
	collectionFactory := context.NewCollectionFactory()

	if err := collectionFactory.LocalRepoCollection().ForEach(checkRepo); err != nil {
		return err
	}
	if err := collectionFactory.RemoteRepoCollection().ForEach(checkMirror); err != nil {
		return err
	}
	if err := collectionFactory.SnapshotCollection().ForEach(checkSnapshot); err != nil {
		return err
	}
	return collectionFactory.PublishedRepoCollection().ForEach(checkPublishedRepo)
}

// removeDangling returns reflist without references to missing packages
func removeDangling(reflist *deb.SplitRefList, packageCollection *deb.PackageCollection) (*deb.SplitRefList, bool, error) {
	dangling, err := deb.FindDanglingReferences(reflist, packageCollection)
	if err != nil {
		return nil, false, fmt.Errorf("find dangling references: %w", err)
	}

	if dangling.Len() == 0 {
		return reflist, false, nil
	}

	_ = dangling.ForEach(func(ref []byte) error {
		context.Progress().Printf("Removing dangling database reference %q\n", ref)
		return nil
	})

	return reflist.Subtract(dangling), true, nil
}

func checkRepo(repo *deb.LocalRepo) error {
	collectionFactory := context.NewCollectionFactory()
	repos := collectionFactory.LocalRepoCollection()

	err := repos.LoadComplete(repo, collectionFactory.RefListCollection())
	if err != nil {
		return fmt.Errorf("load complete repo %q: %s", repo.Name, err)
	}

	reflist, changed, err := removeDangling(repo.RefList(), collectionFactory.PackageCollection())
	if err != nil || !changed {
		return err
	}

	repo.UpdateRefList(reflist)
	if err = repos.Update(repo, collectionFactory.RefListCollection()); err != nil {
		return fmt.Errorf("update repo: %w", err)
	}

	return nil
}

func checkMirror(repo *deb.RemoteRepo) error {
	collectionFactory := context.NewCollectionFactory()
	repos := collectionFactory.RemoteRepoCollection()

	err := repos.LoadComplete(repo, collectionFactory.RefListCollection())
	if err != nil {
		return fmt.Errorf("load complete mirror %q: %s", repo.Name, err)
	}

	reflist, changed, err := removeDangling(repo.RefList(), collectionFactory.PackageCollection())
	if err != nil || !changed {
		return err
	}

	repo.UpdateRefList(reflist)
	if err = repos.Update(repo, collectionFactory.RefListCollection()); err != nil {
		return fmt.Errorf("update mirror: %w", err)
	}

	return nil
}

func checkSnapshot(snapshot *deb.Snapshot) error {
	collectionFactory := context.NewCollectionFactory()
	snapshots := collectionFactory.SnapshotCollection()

	err := snapshots.LoadComplete(snapshot, collectionFactory.RefListCollection())
	if err != nil {
		return fmt.Errorf("load complete snapshot %q: %s", snapshot.Name, err)
	}

	reflist, changed, err := removeDangling(snapshot.RefList(), collectionFactory.PackageCollection())
	if err != nil || !changed {
		return err
	}

	snapshot.UpdateRefList(reflist)
	if err = snapshots.Update(snapshot, collectionFactory.RefListCollection()); err != nil {
		return fmt.Errorf("update snapshot: %w", err)
	}

	return nil
}

func checkPublishedRepo(published *deb.PublishedRepo) error {
	// published snapshots and mirrors use the reflists checked above
	if published.SourceKind != deb.SourceLocalRepo {
		return nil
	}

	collectionFactory := context.NewCollectionFactory()
	publishedRepos := collectionFactory.PublishedRepoCollection()

	err := publishedRepos.LoadComplete(published, collectionFactory)
	if err != nil {
		return fmt.Errorf("load complete published repo %s: %s", published, err)
	}

	updated := false
	for _, component := range published.Components() {
		reflist, changed, err := removeDangling(published.RefList(component), collectionFactory.PackageCollection())
		if err != nil {
			return err
		}
		if changed {
			published.UpdateRefList(component, reflist)
			updated = true
		}
	}

	if updated {
		if err = publishedRepos.Update(published, collectionFactory.RefListCollection()); err != nil {
			return fmt.Errorf("update published repo: %w", err)
		}
	}

	return nil
}
