#!/bin/sh
WORK_DIR=`dirname "$0"`
if [ "$WORK_DIR" = "." ]; then
  WORK_DIR=$PWD
fi

REPO_URL=$(git remote -v get-url origin)

useage(){
      echo "Usage: ./run.sh"
      echo "-n new_tag"
      echo "-o old_tag"
      echo "-d repo_dir"
      echo "-l code_language"
      exit 1
}

while getopts 'r:n:o:d:l:h' option; do
    case "$option" in
        n) new_tag=$OPTARG;;
        o) old_tag=$OPTARG;;
        d) repo_dir=$OPTARG;;
        l) code_language=$OPTARG;;
        h) useage;;
        ?) useage;;
    esac
done

golang_ut(){
    echo "golang_ut $1 $2 $3 $4"
    cd "$WORK_DIR"/"$1"/"$2" || exit
    pwd
    git reset --hard
    git checkout "$3"
    go mod tidy
    go mod tidy
    # go mod download
    data_file="coverage-$3.data"
    go test -race -coverpkg=./...  -coverprofile="$data_file" -timeout=10s ./...
    go tool cover -func="$data_file" -o "$WORK_DIR"/"$4"
    cd "$WORK_DIR" || exit
}

main(){
    # only golang is supported for now
    if [ "$code_language" != "golang" ]; then
        exit 2
    fi
    _new_file="coverage-$new_tag.txt"
    _old_file="coverage-$old_tag.txt"
    _project_dir="go_project"
    rm -rf $_project_dir
    # clone gitlab code to go_project dir
    git clone "$REPO_URL" $_project_dir
    # get ut coverage results for the two tags
    if [ "$code_language" = "golang" ]; then
        golang_ut $_project_dir "$repo_dir" "$new_tag" "$_new_file"
        golang_ut $_project_dir "$repo_dir" "$old_tag" "$_old_file"
    fi
    rm -rf $_project_dir
    # run diff.py to compare the two result files, a diff-*.txt file will be created
    python3 diff.py -new_file "$_new_file" -old_file "$_old_file"
}

main