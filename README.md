# About

Right now I have nothing to say.

# Downloading

```
git clone --recurse-submodules https://github.com/KLARKOFF/top_books.git
```

I use vibecoded web scrapper for annas archive. 
Run the following command inside the apis folder to build it:

```
docker build -t annas-archive-api .
```

After that you will be able to start API with the following command:

```
docker run --rm -p 3000:3000 annas-archive-api
```
